package enums

// CvssWeightEnum los pesos y constantes de la formula base de la especificacion CVSS v3.1 (seccion 7.4 y apendice A).
// Los mapas van por valor de la metrica (AV:N -> 0.85); PR cambia si el ambito cambia (S:C).
//   - IMPACT_*: Impact = 6.42 x ISS (S:U) o 7.52 x (ISS - 0.029) - 3.25 x (ISS - 0.02)^15 (S:C).
//   - EXPLOITABILITY_FACTOR: Exploitability = 8.22 x AV x AC x PR x UI.
//   - SCOPE_CHANGED_FACTOR: con S:C la suma se multiplica por 1.08. MAX_SCORE: la nota no pasa de 10.
//   - ROUND_UP_*: el Roundup sin errores de coma flotante (entero x 100000, paso de 10000, un decimal).
var CvssWeightEnum = struct {
    ATTACK_VECTOR        map[string]float64
    ATTACK_COMPLEXITY    map[string]float64
    PRIVILEGES_UNCHANGED map[string]float64
    PRIVILEGES_CHANGED   map[string]float64
    USER_INTERACTION     map[string]float64
    IMPACT               map[string]float64

    IMPACT_UNCHANGED_FACTOR     float64
    IMPACT_CHANGED_FACTOR       float64
    IMPACT_CHANGED_OFFSET       float64
    IMPACT_CHANGED_POWER_FACTOR float64
    IMPACT_CHANGED_POWER_OFFSET float64
    IMPACT_CHANGED_EXPONENT     float64
    EXPLOITABILITY_FACTOR       float64
    SCOPE_CHANGED_FACTOR        float64
    MAX_SCORE                   float64

    ROUND_UP_SCALE    float64
    ROUND_UP_STEP     int64
    ROUND_UP_DECIMALS float64
}{
    ATTACK_VECTOR:        map[string]float64{"N": 0.85, "A": 0.62, "L": 0.55, "P": 0.2},
    ATTACK_COMPLEXITY:    map[string]float64{"L": 0.77, "H": 0.44},
    PRIVILEGES_UNCHANGED: map[string]float64{"N": 0.85, "L": 0.62, "H": 0.27},
    PRIVILEGES_CHANGED:   map[string]float64{"N": 0.85, "L": 0.68, "H": 0.5},
    USER_INTERACTION:     map[string]float64{"N": 0.85, "R": 0.62},
    IMPACT:               map[string]float64{"H": 0.56, "L": 0.22, "N": 0},

    IMPACT_UNCHANGED_FACTOR:     6.42,
    IMPACT_CHANGED_FACTOR:       7.52,
    IMPACT_CHANGED_OFFSET:       0.029,
    IMPACT_CHANGED_POWER_FACTOR: 3.25,
    IMPACT_CHANGED_POWER_OFFSET: 0.02,
    IMPACT_CHANGED_EXPONENT:     15,
    EXPLOITABILITY_FACTOR:       8.22,
    SCOPE_CHANGED_FACTOR:        1.08,
    MAX_SCORE:                   10,

    ROUND_UP_SCALE:    100000,
    ROUND_UP_STEP:     10000,
    ROUND_UP_DECIMALS: 10,
}
