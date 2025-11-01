package incidentesModel

type Incidente struct {
	ID             int      `json:"id" `
	EventoID       int      `json:"id_evento" `
	Descripcion    string   `json:"descripcion" `
	FechaHora      string   `json:"fecha_hora,omitempty" `
	EstadoEventoID *int     `json:"id_estado_evento,omitempty" `
	Latitud        *float64 `json:"latitud,omitempty" `
	Longitud       *float64 `json:"longitud,omitempty" `
}
