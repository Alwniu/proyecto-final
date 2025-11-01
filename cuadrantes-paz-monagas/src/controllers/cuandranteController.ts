import axios from "axios";

const apiUrl = import.meta.env.VITE_API_URL;

interface Cuadrante {
  nombre: string;
  latitud: number;
  longitud: number;
  codigo: string;
  municipio: string;
  responsable: string;
  sector: string;
}

export async function registrarCuadrante(cuadrante: Cuadrante): Promise<any> {
  try {
    const response = await axios.post("http://127.0.0.1:3000/api/cuadrantes", cuadrante, {
      headers: { "Content-Type": "application/json" },
    });
    return response.data;
  } catch (error) {
    throw error;
  }
}

export async function registrarCuadrante1(cuadrante: Cuadrante): Promise<any> {
  try {
    const response = await axios.post(`${apiUrl}/api/cuadrantes`, cuadrante, {
      headers: { "Content-Type": "application/json" },
    });
    return response.data;
  } catch (error) {
    throw error;
  }
}

export async function obtenerTodosCuandrantes(): Promise<any> {
    try {
    const response = await axios.get("http://127.0.0.1:3000/api/cuadrantes");
    return response.data;
  } catch (error) {
    throw error;
  }
}

export async function obtenerTodosCuandrantes1(): Promise<any> {
    try {
    const response = await axios.get(`${apiUrl}/api/cuadrantes`);
    return response.data;
  } catch (error) {
    throw error;
  }
}