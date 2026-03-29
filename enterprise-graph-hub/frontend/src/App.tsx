import { ApolloProvider } from "@apollo/client";
import { BrowserRouter, Routes, Route, NavLink } from "react-router-dom";
import { apolloClient } from "./lib/apollo";
import { GraphVisualiser } from "./components/graph/GraphVisualiser";
import { PipelineDashboard } from "./components/dashboard/PipelineDashboard";
import { useState } from "react";

function App() {
  const [selectedNode, setSelectedNode] = useState<{id: string, type: string} | null>(null);

  return (
    <ApolloProvider client={apolloClient}>
      <BrowserRouter>
        <div className="app">
          {/* Sidebar nav */}
          <nav className="sidebar">
            <div className="logo">
              <span className="logo-icon">⬡</span>
              <span className="logo-text">EnterpriseGraph</span>
            </div>
            <NavLink to="/" className="nav-link" end>Graph View</NavLink>
            <NavLink to="/pipeline" className="nav-link">Pipeline</NavLink>
            <NavLink to="/systems" className="nav-link">Systems</NavLink>
            <NavLink to="/organisations" className="nav-link">Organisations</NavLink>
          </nav>

          {/* Main content */}
          <main className="main">
            <Routes>
              <Route
                path="/"
                element={
                  <div className="graph-page">
                    <div className="page-header">
                      <h1>Entity Graph</h1>
                      <p>Live relationship map — Organisations · People · Systems</p>
                    </div>
                    {selectedNode && (
                      <div className="selection-bar">
                        Selected: <strong>{selectedNode.type}</strong> — {selectedNode.id}
                      </div>
                    )}
                    <div className="graph-container">
                      <GraphVisualiser
                        onNodeSelect={(id, type) => setSelectedNode({ id, type })}
                      />
                    </div>
                  </div>
                }
              />
              <Route
                path="/pipeline"
                element={
                  <div className="pipeline-page">
                    <div className="page-header">
                      <h1>Pipeline Monitor</h1>
                      <p>Real-time ingestion job status — Go concurrent workers</p>
                    </div>
                    <PipelineDashboard />
                  </div>
                }
              />
              <Route
                path="/systems"
                element={
                  <div className="page">
                    <div className="page-header">
                      <h1>Connected Systems</h1>
                      <p>Register and manage integration endpoints</p>
                    </div>
                    <div className="placeholder">Systems management UI — wire to useOrganisations hook</div>
                  </div>
                }
              />
              <Route
                path="/organisations"
                element={
                  <div className="page">
                    <div className="page-header">
                      <h1>Organisations</h1>
                      <p>Entity registry and relationship management</p>
                    </div>
                    <div className="placeholder">Organisation CRUD — wire to useCreateOrganisation hook</div>
                  </div>
                }
              />
            </Routes>
          </main>
        </div>
      </BrowserRouter>
    </ApolloProvider>
  );
}

export default App;
