// GraphQL query hooks — typed wrappers around Apollo useQuery/useMutation/useSubscription
// One file per domain area, keeps components clean.
import { gql, useQuery, useMutation, useSubscription } from "@apollo/client";

// ── Fragments ─────────────────────────────────────────────────────────────────
const SYSTEM_FIELDS = gql`
  fragment SystemFields on System {
    id
    name
    type
    status
    endpoint
    authMethod
  }
`;

const ORG_FIELDS = gql`
  fragment OrgFields on Organisation {
    id
    name
    type
    industry
    createdAt
  }
`;

// ── Organisation Queries ──────────────────────────────────────────────────────
export const GET_ORGANISATIONS = gql`
  ${ORG_FIELDS}
  query GetOrganisations($limit: Int) {
    organisations(limit: $limit) {
      ...OrgFields
      people { id firstName lastName role }
      systems { id name type status }
    }
  }
`;

export const GET_ORG = gql`
  ${ORG_FIELDS}
  query GetOrganisation($id: ID!) {
    organisation(id: $id) {
      ...OrgFields
      people { id firstName lastName email role }
      systems { ...SystemFields }
      subsidiaries { id name type }
      contracts { id reference status value }
    }
  }
`;

// Graph traversal — finds all systems connected to an org up to N hops
export const GET_CONNECTED_SYSTEMS = gql`
  ${SYSTEM_FIELDS}
  query ConnectedSystems($orgId: ID!, $maxHops: Int) {
    connectedSystems(organisationId: $orgId, maxHops: $maxHops) {
      ...SystemFields
    }
  }
`;

// Shortest path between two entities — graph power query
export const GET_SHORTEST_PATH = gql`
  query ShortestPath($fromId: ID!, $toId: ID!) {
    shortestPath(fromId: $fromId, toId: $toId) {
      id
      label
      type
      connectionCount
    }
  }
`;

// ── Pipeline Queries ──────────────────────────────────────────────────────────
export const GET_PIPELINE_JOBS = gql`
  query GetPipelineJobs($status: PipelineStatus) {
    pipelineJobs(status: $status) {
      id
      name
      status
      progress
      recordsProcessed
      recordsFailed
      startedAt
      completedAt
      error
    }
  }
`;

export const GET_GRAPH_STATS = gql`
  query GetGraphStats {
    graphStats {
      totalNodes
      totalRelationships
      nodesByType
      mostConnectedEntity {
        id
        label
        type
        connectionCount
      }
    }
  }
`;

// ── Mutations ─────────────────────────────────────────────────────────────────
export const CREATE_ORGANISATION = gql`
  mutation CreateOrganisation($input: CreateOrganisationInput!) {
    createOrganisation(input: $input) {
      id
      name
      type
    }
  }
`;

export const CONNECT_SYSTEMS = gql`
  mutation ConnectSystems($sourceId: ID!, $targetId: ID!, $flowName: String!) {
    connectSystems(sourceId: $sourceId, targetId: $targetId, flowName: $flowName) {
      id
      name
      status
    }
  }
`;

export const TRIGGER_INGESTION = gql`
  mutation TriggerIngestion($systemId: ID!) {
    triggerIngestion(systemId: $systemId) {
      id
      name
      status
    }
  }
`;

// ── Subscriptions (real-time pipeline updates) ────────────────────────────────
export const PIPELINE_JOB_UPDATED = gql`
  subscription PipelineJobUpdated($jobId: ID!) {
    pipelineJobUpdated(jobId: $jobId) {
      id
      status
      progress
      recordsProcessed
      recordsFailed
      error
    }
  }
`;

// ── Typed hooks ───────────────────────────────────────────────────────────────
export interface Organisation {
  id: string;
  name: string;
  type: string;
  industry?: string;
  createdAt: string;
  people?: Person[];
  systems?: System[];
}

export interface Person {
  id: string;
  firstName: string;
  lastName: string;
  email: string;
  role?: string;
}

export interface System {
  id: string;
  name: string;
  type: string;
  status: string;
  endpoint?: string;
  authMethod: string;
}

export interface PipelineJob {
  id: string;
  name: string;
  status: string;
  progress: number;
  recordsProcessed: number;
  recordsFailed: number;
  startedAt?: string;
  completedAt?: string;
  error?: string;
}

export function useOrganisations(limit = 20) {
  return useQuery<{ organisations: Organisation[] }>(GET_ORGANISATIONS, {
    variables: { limit },
  });
}

export function useOrganisation(id: string) {
  return useQuery<{ organisation: Organisation }>(GET_ORG, {
    variables: { id },
    skip: !id,
  });
}

export function usePipelineJobs(status?: string) {
  return useQuery<{ pipelineJobs: PipelineJob[] }>(GET_PIPELINE_JOBS, {
    variables: { status },
    pollInterval: 5000, // refresh every 5s
  });
}

export function useGraphStats() {
  return useQuery(GET_GRAPH_STATS);
}

export function usePipelineSubscription(jobId: string) {
  return useSubscription<{ pipelineJobUpdated: PipelineJob }>(
    PIPELINE_JOB_UPDATED,
    { variables: { jobId }, skip: !jobId }
  );
}

export function useCreateOrganisation() {
  return useMutation(CREATE_ORGANISATION, {
    refetchQueries: [{ query: GET_ORGANISATIONS }],
  });
}

export function useTriggerIngestion() {
  return useMutation(TRIGGER_INGESTION, {
    refetchQueries: [{ query: GET_PIPELINE_JOBS }],
  });
}
