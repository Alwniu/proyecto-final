import axios from "axios";


export interface Incidente {
  id: number;
  id_evento: number;
  descripcion: string;
  fecha_hora?: string;
  id_estado_evento?: number | null;
  latitud?: number | null;
  longitud?: number | null;
}

export async function obtenerTodasIncidencias(): Promise<any> {
    try {
    const response = await axios.get("http://127.0.0.1:3000/api/incidencias");
    return response.data;
  } catch (error) {
    throw error;
  }
}

export async function crearIncidente(incidente: Incidente): Promise<any> {
    try {
    const response = await axios.post("http://127.0.0.1:3000/api/incidencias", incidente, {
      headers: { "Content-Type": "application/json" },
    })
    return response.data;
  } catch (error) {
    throw error;
  }
}