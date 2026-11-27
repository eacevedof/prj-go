-- modulo cves: el inventario actual de la infra de cada agente y lo que se sabe de sus vulnerabilidades.
--
-- app_infra_components: la foto de ahora de cada pieza (contenedor, servicio nativo o el propio sistema) que manda el
-- monitor infra_versions del siem-client. La mantiene el worker de la cola al procesar eventos infra_component
-- (detected/changed/present -> upsert por agente + component_key; removed -> delete). component_key es la misma clave
-- que usa el agente: origen|donde (contenedor o ejecutable)|producto. Se borra con su agente o su proyecto.
--
-- app_cve_checks: una fila por producto+version distinto del inventario: si se puede consultar (hay mapa a OSV Bitnami),
-- si la rama esta sin soporte (endoflife.date), cuando se miro y el ultimo error.
-- app_cve_vulnerabilities: una fila por vulnerabilidad de OSV (detalle cacheado: solo se vuelve a pedir si cambia su
-- modified), con EPSS y si esta en la lista KEV de CISA.
-- app_cve_component_matches: que vulnerabilidades afectan a cada producto+version y en que version se arreglan. Es por
-- producto+version, no por agente: dos agentes con redis 7.4.12 comparten las mismas filas.

CREATE TABLE app_infra_components
(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL REFERENCES app_projects (id) ON DELETE CASCADE,
    agent_id INTEGER NOT NULL REFERENCES app_agents (id) ON DELETE CASCADE,
    component_key VARCHAR(1000) NOT NULL,
    origin VARCHAR(20) NOT NULL,
    product VARCHAR(100) NOT NULL,
    version VARCHAR(100) NOT NULL DEFAULT '',
    version_source VARCHAR(100) NOT NULL DEFAULT '',
    name VARCHAR(300) NOT NULL DEFAULT '',
    image VARCHAR(500) NOT NULL DEFAULT '',
    exe VARCHAR(500) NOT NULL DEFAULT '',
    is_exposed INTEGER NOT NULL DEFAULT 0 CHECK (is_exposed IN (0, 1)),
    ports TEXT NOT NULL DEFAULT '[]',
    first_seen_at TEXT NOT NULL,
    last_seen_at TEXT NOT NULL
);

CREATE UNIQUE INDEX uk_infra_components_agent_id_component_key ON app_infra_components (agent_id, component_key);
CREATE INDEX idx_infra_components_product_version ON app_infra_components (product, version);
CREATE INDEX idx_infra_components_project_id ON app_infra_components (project_id);

CREATE TABLE app_cve_checks
(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product VARCHAR(100) NOT NULL,
    version VARCHAR(100) NOT NULL,
    osv_package VARCHAR(100) NOT NULL DEFAULT '',
    is_supported INTEGER NOT NULL DEFAULT 0 CHECK (is_supported IN (0, 1)),
    is_eol INTEGER NULL CHECK (is_eol IN (0, 1)),
    eol_date TEXT NULL,
    latest_version VARCHAR(100) NOT NULL DEFAULT '',
    checked_at TEXT NOT NULL,
    last_error TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX uk_cve_checks_product_version ON app_cve_checks (product, version);

CREATE TABLE app_cve_vulnerabilities
(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    osv_id VARCHAR(100) NOT NULL UNIQUE,
    cve_id VARCHAR(100) NOT NULL,
    aliases TEXT NOT NULL DEFAULT '[]',
    summary TEXT NOT NULL DEFAULT '',
    details TEXT NOT NULL DEFAULT '',
    severity VARCHAR(10) NOT NULL DEFAULT 'unknown' CHECK (severity IN ('critical', 'high', 'medium', 'low', 'unknown')),
    cvss_score REAL NULL,
    cvss_vector VARCHAR(200) NOT NULL DEFAULT '',
    epss REAL NULL,
    epss_percentile REAL NULL,
    is_kev INTEGER NOT NULL DEFAULT 0 CHECK (is_kev IN (0, 1)),
    kev_date_added TEXT NULL,
    published_at TEXT NULL,
    modified_at TEXT NULL,
    "references" TEXT NOT NULL DEFAULT '[]',
    affected TEXT NOT NULL DEFAULT '[]',
    checked_at TEXT NOT NULL
);

CREATE INDEX idx_cve_vulnerabilities_cve_id ON app_cve_vulnerabilities (cve_id);

CREATE TABLE app_cve_component_matches
(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product VARCHAR(100) NOT NULL,
    version VARCHAR(100) NOT NULL,
    vulnerability_id INTEGER NOT NULL REFERENCES app_cve_vulnerabilities (id) ON DELETE CASCADE,
    fixed_version VARCHAR(100) NOT NULL DEFAULT '',
    checked_at TEXT NOT NULL
);

CREATE UNIQUE INDEX uk_cve_component_matches ON app_cve_component_matches (product, version, vulnerability_id);
CREATE INDEX idx_cve_component_matches_vulnerability_id ON app_cve_component_matches (vulnerability_id);
