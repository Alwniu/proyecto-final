package CuadranteModel

type Cuadrante struct {
	ID          int     `json:"id"`
	Name        string  `json:"nombre"`
	Latitud     float64 `json:"latitud"`
	Longitud    float64 `json:"longitud"`
	Codigo      string  `json:"codigo"`
	Municipiio  string  `json:"municipio"`
	Responsable string  `json:"responsable"`
	Sector      string  `json:"sector"`
}
