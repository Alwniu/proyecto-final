package CuadrantesInternal

import (
	"database/sql"
	"fmt"
	db "wai/estructura/database"
	"wai/estructura/models/CuadranteModel"
)

func ObetenerCuadrantes() ([]CuadranteModel.Cuadrante, error) {
	rows, err := db.Query(`SELECT id, nombre, latitud, longitud, codigo_identificador, municipio, reponsble, sector FROM cuadrantes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuadrantes []CuadranteModel.Cuadrante
	for rows.Next() {
		var cuad CuadranteModel.Cuadrante
		if err := rows.Scan(&cuad.ID, &cuad.Name, &cuad.Latitud, &cuad.Longitud, &cuad.Codigo, &cuad.Municipiio, &cuad.Responsable, &cuad.Sector); err != nil {
			return nil, err
		}
		cuadrantes = append(cuadrantes, cuad)
	}
	return cuadrantes, nil
}

func ObtenerCuadrante(id int) (*CuadranteModel.Cuadrante, error) {
	row := db.QueryRow(`SELECT id, nombre, latitud, longitud, codigo_identificador, municipio, reponsble, sector FROM cuadrantes WHERE id = ?`, id)
	var cuad CuadranteModel.Cuadrante
	if err := row.Scan(&cuad.ID, &cuad.Name, &cuad.Latitud, &cuad.Longitud, &cuad.Codigo, &cuad.Municipiio, &cuad.Responsable, &cuad.Sector); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &cuad, nil
}

func CrearCuadrantes(cuad CuadranteModel.Cuadrante) (*CuadranteModel.Cuadrante, error) {
	res, err := db.ExecuteQuery(`INSERT INTO cuadrantes(nombre, latitud, longitud, codigo_identificador, municipio, reponsble, sector) VALUES(?, ?, ?, ?, ?, ?, ?);`, cuad.Name, cuad.Longitud, cuad.Latitud, cuad.Codigo, cuad.Municipiio, cuad.Responsable, cuad.Sector)
	if err != nil {
		return nil, err
	}

	id, _ := res.LastInsertId()
	cuad.ID = int(id)
	return &cuad, nil
}

func ActualizarCuadrantes(id int, cuad CuadranteModel.Cuadrante) (*CuadranteModel.Cuadrante, error) {
	res, err := db.ExecuteQuery(`UPDATE cuadrantes SET name = ?, latitud = ?, longitud = ? WHERE id = ?`, cuad.Name, cuad.Longitud, cuad.Latitud, id)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, err
	}

	return &cuad, nil
}

func EliminarCuadrantes(id int) error {
	res, err := db.ExecuteQuery(`DELETE FROM cuadrantes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("no rows affected for id %d", id)
	}
	return nil
}
