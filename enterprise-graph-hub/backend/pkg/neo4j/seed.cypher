// Neo4j seed script — run this in the Neo4j Browser (http://localhost:7474)
// or via cypher-shell to populate the graph with realistic demo data.
//
// Models a realistic enterprise scenario:
// - 3 Organisations (parent + 2 subsidiaries)
// - People with management hierarchy
// - Connected systems with data flows
// - This is the kind of graph Capventis Glu manages

// ── Clear existing data (dev only!) ──────────────────────────────────────────
MATCH (n) DETACH DELETE n;

// ── Organisations ─────────────────────────────────────────────────────────────
CREATE (acme:Organisation {
  id: 'org-001', name: 'Acme Corp', type: 'ENTERPRISE',
  industry: 'Manufacturing', createdAt: datetime()
})
CREATE (acme_uk:Organisation {
  id: 'org-002', name: 'Acme UK Ltd', type: 'SUBSIDIARY',
  industry: 'Manufacturing', createdAt: datetime()
})
CREATE (acme_ie:Organisation {
  id: 'org-003', name: 'Acme Ireland', type: 'SUBSIDIARY',
  industry: 'Manufacturing', createdAt: datetime()
})

// Org hierarchy relationships
CREATE (acme_uk)-[:SUBSIDIARY_OF]->(acme)
CREATE (acme_ie)-[:SUBSIDIARY_OF]->(acme)

// ── People ────────────────────────────────────────────────────────────────────
CREATE (ceo:Person {
  id: 'per-001', firstName: 'Sarah', lastName: 'Chen',
  email: 'sarah.chen@acme.com', role: 'CEO', createdAt: datetime()
})
CREATE (cto:Person {
  id: 'per-002', firstName: 'James', lastName: 'Murphy',
  email: 'james.murphy@acme.com', role: 'CTO', createdAt: datetime()
})
CREATE (dev1:Person {
  id: 'per-003', firstName: 'Priya', lastName: 'Nair',
  email: 'priya.nair@acme.com', role: 'Lead Developer', createdAt: datetime()
})
CREATE (analyst:Person {
  id: 'per-004', firstName: 'Tom', lastName: 'Walsh',
  email: 'tom.walsh@acme.ie', role: 'Data Analyst', createdAt: datetime()
})

// Employment relationships
CREATE (acme)-[:EMPLOYS]->(ceo)
CREATE (acme)-[:EMPLOYS]->(cto)
CREATE (acme)-[:EMPLOYS]->(dev1)
CREATE (acme_ie)-[:EMPLOYS]->(analyst)

// Management hierarchy
CREATE (ceo)-[:MANAGES]->(cto)
CREATE (cto)-[:MANAGES]->(dev1)

// ── Systems ───────────────────────────────────────────────────────────────────
CREATE (crm:System {
  id: 'sys-001', name: 'Salesforce CRM', type: 'CRM',
  endpoint: 'https://acme.salesforce.com/api', authMethod: 'OAUTH2',
  status: 'ACTIVE', createdAt: datetime()
})
CREATE (erp:System {
  id: 'sys-002', name: 'SAP ERP', type: 'ERP',
  endpoint: 'https://erp.acme.internal', authMethod: 'JWT',
  status: 'ACTIVE', createdAt: datetime()
})
CREATE (analytics:System {
  id: 'sys-003', name: 'Qlik Analytics', type: 'ANALYTICS',
  endpoint: 'https://analytics.acme.com', authMethod: 'API_KEY',
  status: 'ACTIVE', createdAt: datetime()
})
CREATE (support:System {
  id: 'sys-004', name: 'Zendesk Support', type: 'SUPPORT',
  endpoint: 'https://acme.zendesk.com/api/v2', authMethod: 'API_KEY',
  status: 'ACTIVE', createdAt: datetime()
})
CREATE (legacy:System {
  id: 'sys-005', name: 'Legacy Oracle DB', type: 'LEGACY',
  endpoint: 'jdbc:oracle://legacy.acme.internal:1521', authMethod: 'BASIC',
  status: 'DEGRADED', createdAt: datetime()
})

// Org → System ownership
CREATE (acme)-[:USES]->(crm)
CREATE (acme)-[:USES]->(erp)
CREATE (acme)-[:USES]->(analytics)
CREATE (acme)-[:USES]->(support)
CREATE (acme)-[:USES]->(legacy)

// People → System access
CREATE (cto)-[:HAS_ACCESS_TO]->(crm)
CREATE (cto)-[:HAS_ACCESS_TO]->(erp)
CREATE (dev1)-[:HAS_ACCESS_TO]->(crm)
CREATE (dev1)-[:HAS_ACCESS_TO]->(analytics)
CREATE (analyst)-[:HAS_ACCESS_TO]->(analytics)

// ── Data Flows (system-to-system integrations) ─────────────────────────────
// This models what Glu connects — each flow is a pipeline between systems
CREATE (flow1:DataFlow {
  id: 'flow-001', name: 'CRM → Analytics Sync',
  recordsPerHour: 5000, status: 'RUNNING', createdAt: datetime()
})
CREATE (flow2:DataFlow {
  id: 'flow-002', name: 'ERP → Legacy Migration',
  recordsPerHour: 200, status: 'RUNNING', createdAt: datetime()
})
CREATE (flow3:DataFlow {
  id: 'flow-003', name: 'Support → Analytics',
  recordsPerHour: 1200, status: 'RUNNING', createdAt: datetime()
})

// Flow relationships
CREATE (crm)-[:PRODUCES]->(flow1)
CREATE (flow1)-[:FLOWS_TO]->(analytics)
CREATE (erp)-[:PRODUCES]->(flow2)
CREATE (flow2)-[:FLOWS_TO]->(legacy)
CREATE (support)-[:PRODUCES]->(flow3)
CREATE (flow3)-[:FLOWS_TO]->(analytics)

// Direct system connections (what Glu's CONNECTS_TO models)
CREATE (crm)-[:CONNECTS_TO]->(analytics)
CREATE (erp)-[:CONNECTS_TO]->(legacy)
CREATE (support)-[:CONNECTS_TO]->(analytics)

// ── Verify the graph ──────────────────────────────────────────────────────────
MATCH (n) RETURN labels(n)[0] as type, count(n) as count ORDER BY count DESC;

// Expected output:
// Organisation: 3
// Person:       4
// System:       5
// DataFlow:     3

// ── Try a traversal query ─────────────────────────────────────────────────────
// Find all systems reachable from Acme Corp within 2 hops:
MATCH path = (o:Organisation {id: 'org-001'})-[*1..2]-(s:System)
RETURN DISTINCT s.name, s.type, s.status, length(path) as hops
ORDER BY hops;

// Shortest path between Analyst and CRM system:
MATCH (a:Person {id: 'per-004'}), (s:System {id: 'sys-001'})
MATCH path = shortestPath((a)-[*]-(s))
RETURN [n in nodes(path) | coalesce(n.name, n.firstName + ' ' + n.lastName)] as pathNames;
