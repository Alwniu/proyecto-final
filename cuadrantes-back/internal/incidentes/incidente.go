package incidentesInternal

import (
	"database/sql"
	"fmt"
	db "wai/estructura/database"
	"wai/estructura/models/incidentesModel"
)

func ObetenerIncidentes() ([]incidentesModel.Incidente, error) {
	rows, err := db.Query(`SELECT id, id_evento, descripcion, fecha_hora, id_estado_evento, latitud, longitud FROM incidencia;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var Incidentes []incidentesModel.Incidente
	for rows.Next() {
		var inci incidentesModel.Incidente
		if err := rows.Scan(&inci.ID, &inci.EventoID, &inci.Descripcion, &inci.FechaHora, &inci.EstadoEventoID, &inci.Latitud, &inci.Longitud); err != nil {
			return nil, err
		}
		Incidentes = append(Incidentes, inci)
	}
	return Incidentes, nil
}

func ObtenerIncidente(id int) (*incidentesModel.Incidente, error) {
	row := db.QueryRow(`SELECT id, id_evento, descripcion, fecha_hora, id_estado_evento, latitud, longitud FROM incidencia WHERE id = ?`, id)
	var inci incidentesModel.Incidente
	if err := row.Scan(&inci.ID, &inci.EventoID, &inci.Descripcion, &inci.FechaHora, &inci.EstadoEventoID, &inci.Latitud, &inci.Longitud); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &inci, nil
}

func CrearIncidentes(inci incidentesModel.Incidente) (*incidentesModel.Incidente, error) {
	res, err := db.ExecuteQuery(`INSERT INTO incidencia (id_evento, descripcion, fecha_hora, id_estado_evento, latitud, longitud) VALUES(?, ?, ?, ?, ?, ?);`, inci.EventoID, inci.Descripcion, inci.FechaHora, inci.EstadoEventoID, inci.Latitud, inci.Longitud)
	if err != nil {
		return nil, err
	}

	id, _ := res.LastInsertId()
	inci.ID = int(id)
	return &inci, nil
}

func ActualizarIncidentes(id int, inci incidentesModel.Incidente) (*incidentesModel.Incidente, error) {
	res, err := db.ExecuteQuery(`UPDATE incidencia SET id_evento=?, descripcion='?', fecha_hora=?, id_estado_evento=?, latitud=?, longitud=? WHERE id=?;`, inci.EventoID, inci.Descripcion, inci.FechaHora, inci.EstadoEventoID, inci.Latitud, inci.Longitud, id)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, err
	}

	return &inci, nil
}

func EliminarIncidentes(id int) error {
	res, err := db.ExecuteQuery(`DELETE FROM incidencia WHERE id=?;`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("no rows affected for id %d", id)
	}
	return nil
}
