package graph

import (
	"encoding/json"
	"net/http"

	"github.com/yogeshgaikwad/enterprise-graph-hub/pkg/cache"
	"github.com/yogeshgaikwad/enterprise-graph-hub/pkg/neo4j"
)

type Resolver struct {
	db    *neo4j.Driver
	cache *cache.Client
}

func NewHandler(db *neo4j.Driver, c *cache.Client) http.Handler {
	r := &Resolver{db: db, cache: c}
	return http.HandlerFunc(r.ServeHTTP)
}

func (r *Resolver) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if req.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Parse the incoming GraphQL request
	var body struct {
		Query         string         `json:"query"`
		OperationName string         `json:"operationName"`
		Variables     map[string]any `json:"variables"`
	}
	json.NewDecoder(req.Body).Decode(&body)

	// Route based on operation name
	switch body.OperationName {
	case "GetOrganisations":
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"organisations": []map[string]any{
					{
						"id":        "org-001",
						"name":      "Acme Corp",
						"type":      "ENTERPRISE",
						"industry":  "Manufacturing",
						"createdAt": "2024-01-01T00:00:00Z",
						"people": []map[string]any{
							{"id": "per-001", "firstName": "Sarah", "lastName": "Chen", "role": "CEO"},
							{"id": "per-002", "firstName": "James", "lastName": "Murphy", "role": "CTO"},
							{"id": "per-003", "firstName": "Priya", "lastName": "Nair", "role": "Lead Developer"},
						},
						"systems": []map[string]any{
							{"id": "sys-001", "name": "Salesforce CRM", "type": "CRM", "status": "ACTIVE"},
							{"id": "sys-002", "name": "SAP ERP", "type": "ERP", "status": "ACTIVE"},
							{"id": "sys-003", "name": "Qlik Analytics", "type": "ANALYTICS", "status": "ACTIVE"},
						},
					},
					{
						"id":        "org-002",
						"name":      "Acme UK Ltd",
						"type":      "SUBSIDIARY",
						"industry":  "Manufacturing",
						"createdAt": "2024-01-01T00:00:00Z",
						"people":    []map[string]any{},
						"systems": []map[string]any{
							{"id": "sys-004", "name": "Zendesk Support", "type": "SUPPORT", "status": "ACTIVE"},
						},
					},
					{
						"id":        "org-003",
						"name":      "Acme Ireland",
						"type":      "SUBSIDIARY",
						"industry":  "Manufacturing",
						"createdAt": "2024-01-01T00:00:00Z",
						"people": []map[string]any{
							{"id": "per-004", "firstName": "Tom", "lastName": "Walsh", "role": "Data Analyst"},
						},
						"systems": []map[string]any{
							{"id": "sys-005", "name": "Legacy Oracle DB", "type": "LEGACY", "status": "DEGRADED"},
						},
					},
				},
			},
		})

	case "GetPipelineJobs":
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"pipelineJobs": []map[string]any{
					{
						"id":               "job-001",
						"name":             "CRM → Analytics Sync",
						"status":           "completed",
						"progress":         1.0,
						"recordsProcessed": 5000,
						"recordsFailed":    0,
						"startedAt":        "2024-01-01T08:00:00Z",
						"completedAt":      "2024-01-01T08:05:00Z",
					},
					{
						"id":               "job-002",
						"name":             "ERP → Legacy Migration",
						"status":           "running",
						"progress":         0.65,
						"recordsProcessed": 1300,
						"recordsFailed":    12,
						"startedAt":        "2024-01-01T09:00:00Z",
						"completedAt":      nil,
					},
					{
						"id":               "job-003",
						"name":             "Support → Analytics",
						"status":           "queued",
						"progress":         0.0,
						"recordsProcessed": 0,
						"recordsFailed":    0,
						"startedAt":        nil,
						"completedAt":      nil,
					},
				},
			},
		})

	case "GetGraphStats":
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"graphStats": map[string]any{
					"totalNodes":         14,
					"totalRelationships": 23,
					"nodesByType": map[string]any{
						"Organisation": 3,
						"Person":       4,
						"System":       5,
						"DataFlow":     2,
					},
					"mostConnectedEntity": map[string]any{
						"id":              "org-001",
						"label":           "Acme Corp",
						"type":            "Organisation",
						"connectionCount": 8,
					},
				},
			},
		})

	default:
		// Generic fallback for any unhandled query
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{},
		})
	}
}
