package enums

// InfraProductEnum los productos de infra que el agente sabe reconocer. Es el nombre que viaja en product (y el
// source_name del evento): el backend lo cruza con las bases de CVE, asi que va en minusculas y sin version.
var InfraProductEnum = struct {
    NGINX     string
    APACHE    string
    TRAEFIK   string
    HAPROXY   string
    CADDY     string
    PHP       string
    PYTHON    string
    NODE      string
    JAVA      string
    GO        string
    MARIADB   string
    MYSQL     string
    POSTGRES  string
    REDIS     string
    MONGODB   string
    MEMCACHED string
    RABBITMQ  string
    TOMCAT    string
    MSSQL     string
    OPENSSH   string
    DOCKER    string
    LINUX     string
}{
    NGINX:     "nginx",
    APACHE:    "apache",
    TRAEFIK:   "traefik",
    HAPROXY:   "haproxy",
    CADDY:     "caddy",
    PHP:       "php",
    PYTHON:    "python",
    NODE:      "node",
    JAVA:      "java",
    GO:        "go",
    MARIADB:   "mariadb",
    MYSQL:     "mysql",
    POSTGRES:  "postgres",
    REDIS:     "redis",
    MONGODB:   "mongodb",
    MEMCACHED: "memcached",
    RABBITMQ:  "rabbitmq",
    TOMCAT:    "tomcat",
    MSSQL:     "mssql",
    OPENSSH:   "openssh",
    DOCKER:    "docker",
    LINUX:     "linux",
}

// VersionEnvProductEnum variables de entorno con la version que dejan las imagenes oficiales de Docker Hub
// (`ENV NGINX_VERSION 1.27.2` en su Dockerfile) -> producto. Una imagen propia FROM php:8.3-fpm las hereda.
var VersionEnvProductEnum = map[string]string{
    "NGINX_VERSION":     InfraProductEnum.NGINX,
    "HTTPD_VERSION":     InfraProductEnum.APACHE,
    "HAPROXY_VERSION":   InfraProductEnum.HAPROXY,
    "CADDY_VERSION":     InfraProductEnum.CADDY,
    "PHP_VERSION":       InfraProductEnum.PHP,
    "PYTHON_VERSION":    InfraProductEnum.PYTHON,
    "NODE_VERSION":      InfraProductEnum.NODE,
    "JAVA_VERSION":      InfraProductEnum.JAVA,
    "GOLANG_VERSION":    InfraProductEnum.GO,
    "MARIADB_VERSION":   InfraProductEnum.MARIADB,
    "MYSQL_VERSION":     InfraProductEnum.MYSQL,
    "PG_VERSION":        InfraProductEnum.POSTGRES,
    "REDIS_VERSION":     InfraProductEnum.REDIS,
    "MONGO_VERSION":     InfraProductEnum.MONGODB,
    "MEMCACHED_VERSION": InfraProductEnum.MEMCACHED,
    "RABBITMQ_VERSION":  InfraProductEnum.RABBITMQ,
    "TOMCAT_VERSION":    InfraProductEnum.TOMCAT,
}

// ImageProductEnum el nombre de una imagen sin registro ni tag (primero entero, "mssql/server"; si no, su ultimo tramo)
// -> producto, para las imagenes que no dejan una variable *_VERSION (traefik) o cuyo nombre no es el del producto
// (httpd, mongo, mssql/server).
var ImageProductEnum = map[string]string{
    "nginx":     InfraProductEnum.NGINX,
    "httpd":     InfraProductEnum.APACHE,
    "traefik":   InfraProductEnum.TRAEFIK,
    "haproxy":   InfraProductEnum.HAPROXY,
    "caddy":     InfraProductEnum.CADDY,
    "php":       InfraProductEnum.PHP,
    "python":    InfraProductEnum.PYTHON,
    "node":      InfraProductEnum.NODE,
    "golang":    InfraProductEnum.GO,
    "mariadb":   InfraProductEnum.MARIADB,
    "mysql":     InfraProductEnum.MYSQL,
    "postgres":  InfraProductEnum.POSTGRES,
    "redis":     InfraProductEnum.REDIS,
    "mongo":     InfraProductEnum.MONGODB,
    "memcached": InfraProductEnum.MEMCACHED,
    "rabbitmq":  InfraProductEnum.RABBITMQ,
    "tomcat":    InfraProductEnum.TOMCAT,

    "mssql/server": InfraProductEnum.MSSQL,
}

// ImageVersionLabelEnum producto -> etiqueta de la imagen con su version, cuando la OCI es la de su base (la de
// mssql/server dice 22.04: la de Ubuntu).
var ImageVersionLabelEnum = map[string]string{
    InfraProductEnum.MSSQL: "com.microsoft.version",
}

// OCI_VERSION_LABEL la etiqueta estandar de version de una imagen (la pone, entre otras, la de traefik).
const OCI_VERSION_LABEL = "org.opencontainers.image.version"

// NativeProgramRuleEnum el nombre del ejecutable de un proceso que escucha -> producto, por prefijo y en este orden
// (php-fpm8.2 y php8.2 son php; python3.11 es python; mysqld puede ser MariaDB: lo corrige la salida de --version).
// Args = lo que se le pasa para que diga su version. Solo se ejecutan estos: un binario desconocido nunca se lanza.
var NativeProgramRuleEnum = []struct {
    Prefix  string
    Product string
    Args    []string
}{
    {Prefix: "nginx", Product: InfraProductEnum.NGINX, Args: []string{"-v"}},
    {Prefix: "apache2", Product: InfraProductEnum.APACHE, Args: []string{"-v"}},
    {Prefix: "httpd", Product: InfraProductEnum.APACHE, Args: []string{"-v"}},
    {Prefix: "traefik", Product: InfraProductEnum.TRAEFIK, Args: []string{"version"}},
    {Prefix: "haproxy", Product: InfraProductEnum.HAPROXY, Args: []string{"-v"}},
    {Prefix: "caddy", Product: InfraProductEnum.CADDY, Args: []string{"version"}},
    {Prefix: "php", Product: InfraProductEnum.PHP, Args: []string{"-v"}},
    {Prefix: "python", Product: InfraProductEnum.PYTHON, Args: []string{"--version"}},
    {Prefix: "node", Product: InfraProductEnum.NODE, Args: []string{"--version"}},
    {Prefix: "java", Product: InfraProductEnum.JAVA, Args: []string{"-version"}},
    {Prefix: "mariadbd", Product: InfraProductEnum.MARIADB, Args: []string{"--version"}},
    {Prefix: "mysqld", Product: InfraProductEnum.MYSQL, Args: []string{"--version"}},
    {Prefix: "postgres", Product: InfraProductEnum.POSTGRES, Args: []string{"--version"}},
    {Prefix: "redis-server", Product: InfraProductEnum.REDIS, Args: []string{"--version"}},
    {Prefix: "mongod", Product: InfraProductEnum.MONGODB, Args: []string{"--version"}},
    {Prefix: "memcached", Product: InfraProductEnum.MEMCACHED, Args: []string{"-V"}},
    {Prefix: "sshd", Product: InfraProductEnum.OPENSSH, Args: []string{"-V"}},
    {Prefix: "dockerd", Product: InfraProductEnum.DOCKER, Args: []string{"--version"}},
}

// MARIADB_OUTPUT_MARK si la salida de mysqld --version lo lleva, es MariaDB ("mysqld  Ver 10.11.6-MariaDB ...").
const MARIADB_OUTPUT_MARK = "mariadb"

// ContainerCgroupMarkEnum un proceso cuyo /proc/<pid>/cgroup lleva alguna de estas marcas vive en un contenedor: ya
// sale por Docker (con la version de su imagen), no se cuenta como nativo.
var ContainerCgroupMarkEnum = []string{"docker", "containerd", "kubepods", "libpod", "lxc"}
