import axios from "axios";


export async function obtenerTodosUsuarios(): Promise<any> {
  try {
    const response = await axios.get("http://127.0.0.1:3000/list");
    return response.data;
  } catch (error) {
    // rethrow so caller can handle errors
    throw error;
  }
}


export async function registrarUsuario(usuario: any): Promise<any> {
  try {
    const response = await axios.post("http://127.0.0.1:3000/register", usuario, {
      headers: { "Content-Type": "application/json" },
    });
    return response.data;
  } catch (error) {
    throw error;
  }
}

export async function elimnarUsuario(id: number): Promise<any> {
  try {
    const response = await axios.delete('http://127.0.0.1:3000/' + id);
    return response.data;
  } catch (error) {
    throw error;
  }
}