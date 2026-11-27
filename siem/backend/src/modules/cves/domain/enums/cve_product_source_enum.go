package enums

// CveProductSource como se pregunta por un producto del inventario: su paquete en el ecosistema Bitnami de OSV (las
// imagenes de Bitnami siguen las versiones upstream: nginx 1.27.2 es nginx 1.27.2) y su producto en endoflife.date.
// EndOfLifeSlug vacio = endoflife.date no lo sigue.
type CveProductSource struct {
    OsvPackage    string
    EndOfLifeSlug string
}

// CveProductSourceEnum producto del inventario (el que manda el siem-client en infra_component) -> fuentes. Es el mapa
// RUNTIMES de claude-scripts/cve/cve_check.py, con los nombres de producto del agente. Lo que no esta (distribucion,
// kernel, motor de Docker, openssh, programas desconocidos) no se consulta: sale con is_supported false.
var CveProductSourceEnum = map[string]CveProductSource{
    "nginx":     {OsvPackage: "nginx", EndOfLifeSlug: "nginx"},
    "apache":    {OsvPackage: "apache", EndOfLifeSlug: "apache-http-server"},
    "php":       {OsvPackage: "php", EndOfLifeSlug: "php"},
    "node":      {OsvPackage: "node", EndOfLifeSlug: "nodejs"},
    "go":        {OsvPackage: "golang", EndOfLifeSlug: "go"},
    "java":      {OsvPackage: "java", EndOfLifeSlug: "eclipse-temurin"},
    "python":    {OsvPackage: "python", EndOfLifeSlug: "python"},
    "mariadb":   {OsvPackage: "mariadb", EndOfLifeSlug: "mariadb"},
    "mysql":     {OsvPackage: "mysql", EndOfLifeSlug: "mysql"},
    "redis":     {OsvPackage: "redis", EndOfLifeSlug: "redis"},
    "postgres":  {OsvPackage: "postgresql", EndOfLifeSlug: "postgresql"},
    "tomcat":    {OsvPackage: "tomcat", EndOfLifeSlug: "tomcat"},
    "traefik":   {OsvPackage: "traefik", EndOfLifeSlug: "traefik"},
    "mongodb":   {OsvPackage: "mongodb", EndOfLifeSlug: "mongodb"},
    "rabbitmq":  {OsvPackage: "rabbitmq", EndOfLifeSlug: "rabbitmq"},
    "haproxy":   {OsvPackage: "haproxy", EndOfLifeSlug: "haproxy"},
    "memcached": {OsvPackage: "memcached", EndOfLifeSlug: ""},
}
