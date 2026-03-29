// Package neo4j wraps the official Neo4j Go driver with
// enterprise-ready connection pooling, retry logic, and helpers
// for the property graph queries used in EnterpriseGraph Hub.
package neo4j

import (
	"context"
	"fmt"
	"time"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// Driver wraps neo4j.DriverWithContext with helpers.
type Driver struct {
	inner neo4j.DriverWithContext
}

// NewDriver creates and verifies a Neo4j connection.
func NewDriver(uri, username, password string) (*Driver, error) {
	d, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(username, password, ""))
	if err != nil {
		return nil, fmt.Errorf("neo4j driver init: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := d.VerifyConnectivity(ctx); err != nil {
		return nil, fmt.Errorf("neo4j connectivity check: %w", err)
	}

	return &Driver{inner: d}, nil
}

// Close releases driver resources.
func (d *Driver) Close() {
	d.inner.Close(context.Background())
}

// RunWrite executes a write transaction (CREATE, MERGE, SET).
// Usage:
//
//	result, err := driver.RunWrite(ctx, `
//	  CREATE (o:Organisation {id: $id, name: $name})
//	  RETURN o
//	`, map[string]any{"id": "123", "name": "Acme"})
func (d *Driver) RunWrite(ctx context.Context, cypher string, params map[string]any) ([]map[string]any, error) {
	session := d.inner.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	result, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		r, err := tx.Run(ctx, cypher, params)
		if err != nil {
			return nil, err
		}
		return collectRecords(ctx, r)
	})
	if err != nil {
		return nil, err
	}
	return result.([]map[string]any), nil
}

// RunRead executes a read transaction (MATCH queries).
func (d *Driver) RunRead(ctx context.Context, cypher string, params map[string]any) ([]map[string]any, error) {
	session := d.inner.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		r, err := tx.Run(ctx, cypher, params)
		if err != nil {
			return nil, err
		}
		return collectRecords(ctx, r)
	})
	if err != nil {
		return nil, err
	}
	return result.([]map[string]any), nil
}

// ── Graph-specific query helpers ──────────────────────────────────────────────

// CreateNode creates a graph node with the given label and properties.
// Uses MERGE to avoid duplicates — idempotent.
func (d *Driver) CreateNode(ctx context.Context, label string, props map[string]any) (map[string]any, error) {
	cypher := fmt.Sprintf(`
		MERGE (n:%s {id: $id})
		ON CREATE SET n += $props, n.createdAt = datetime()
		ON MATCH SET n += $props
		RETURN n
	`, label)

	rows, err := d.RunWrite(ctx, cypher, map[string]any{
		"id":    props["id"],
		"props": props,
	})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return nodeToMap(rows[0]["n"]), nil
}

// CreateRelationship creates a directed edge between two nodes.
// Example: CreateRelationship(ctx, orgID, "EMPLOYS", personID)
func (d *Driver) CreateRelationship(ctx context.Context, fromID, relType, toID string) error {
	cypher := fmt.Sprintf(`
		MATCH (a {id: $fromID}), (b {id: $toID})
		MERGE (a)-[r:%s]->(b)
		RETURN r
	`, relType)

	_, err := d.RunWrite(ctx, cypher, map[string]any{
		"fromID": fromID,
		"toID":   toID,
	})
	return err
}

// TraverseConnected finds all nodes connected to a start node within maxHops.
// This is the core graph traversal — equivalent to an N-depth JOIN in SQL
// but O(connections) rather than O(table size).
func (d *Driver) TraverseConnected(ctx context.Context, startID string, label string, maxHops int) ([]map[string]any, error) {
	cypher := fmt.Sprintf(`
		MATCH path = (start {id: $startID})-[*1..%d]-(connected:%s)
		RETURN DISTINCT connected, length(path) as hops
		ORDER BY hops ASC
	`, maxHops, label)

	return d.RunRead(ctx, cypher, map[string]any{"startID": startID})
}

// ShortestPath finds the shortest relationship path between two entities.
// Extremely powerful for org chart analysis, impact analysis, compliance chains.
func (d *Driver) ShortestPath(ctx context.Context, fromID, toID string) ([]map[string]any, error) {
	cypher := `
		MATCH (a {id: $fromID}), (b {id: $toID})
		MATCH path = shortestPath((a)-[*]-(b))
		RETURN [node in nodes(path) | {id: node.id, name: node.name, type: labels(node)[0]}] as path
	`
	return d.RunRead(ctx, cypher, map[string]any{"fromID": fromID, "toID": toID})
}

// GraphStats returns aggregate statistics about the graph.
func (d *Driver) GraphStats(ctx context.Context) (map[string]any, error) {
	cypher := `
		CALL apoc.meta.stats()
		YIELD nodeCount, relCount, labels
		RETURN nodeCount, relCount, labels
	`
	rows, err := d.RunRead(ctx, cypher, nil)
	if err != nil || len(rows) == 0 {
		return map[string]any{"nodeCount": 0, "relCount": 0}, nil
	}
	return rows[0], nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

func collectRecords(ctx context.Context, result neo4j.ResultWithContext) ([]map[string]any, error) {
	var rows []map[string]any
	for result.Next(ctx) {
		row := make(map[string]any)
		for _, key := range result.Record().Keys {
			row[key] = result.Record().AsMap()[key]
		}
		rows = append(rows, row)
	}
	return rows, result.Err()
}

func nodeToMap(v any) map[string]any {
	if node, ok := v.(neo4j.Node); ok {
		return node.Props
	}
	return nil
}
