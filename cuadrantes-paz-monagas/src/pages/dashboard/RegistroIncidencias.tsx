// src/pages/dashboard/RegistroIncidencias.tsx
import { useEffect, useRef, useState } from 'react';
import { obtenerTodasIncidencias, crearIncidente } from '../../controllers/incidenciasControllers';

// Datos iniciales de incidencias de ejemplo
const incidenciasIniciales = [
  {
    id: 1,
    tipo: 'Delito',
    descripcion: 'Robo reportado cerca del parque central.',
    ubicacion: 'CPZ001',
    fecha: '2025-07-21T18:30',
    estado: 'En proceso'
  },
  {
    id: 2,
    descripcion: 'Accidente vehicular con heridos leves.',
    tipo: 'Emergencia',
    ubicacion: '9.741, -63.189',
    fecha: '2025-07-20T15:15',
    estado: 'Resuelto'
  }
];

let L: any = null;
let mapInstance: any = null;

const loadLeaflet = async () => {
  if (L) return L;

  try {
    // Importación dinámica para evitar problemas en SSR
    const leafletModule = await import('leaflet');
    L = leafletModule.default;

    // Corregir el problema de los iconos en Vite
    delete (L as any).Icon.Default.prototype._getIconUrl;
    (L as any).Icon.Default.mergeOptions({
      iconRetinaUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
      iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon.png',
      shadowUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-shadow.png',
    });

    return L;
  } catch (error) {
    console.error('Error al cargar Leaflet:', error);
    return null;
  }
};

export default function RegistrarIncidecias() {
  const [incidencias, setIncidencias] = useState(incidenciasIniciales);
  const [nuevaIncidencia, setNuevaIncidencia] = useState({
    tipo: 'Delito',
    descripcion: '',
    ubicacion: '',
    fecha: '',
    estado: 'Pendiente'
  });
  const mapRef = useRef<HTMLDivElement>(null);
  let mapInstance: any = null;
  const [mapError, setMapError] = useState(false);
  const [isProcessing, setIsProcessing] = useState(false);
  const [isClient, setIsClient] = useState(false);
  const [formData, setFormData] = useState({
    nombre: '',
    codigo: '',
    municipio: 'Maturín',
    responsable: '',
    coordenadas: [] as [number, number][],
    sector: ''
  });
  const reverseGeocode = async (lat: number, lng: number): Promise<string> => {
    try {
      const response = await fetch(
        `https://nominatim.openstreetmap.org/reverse?format=json&lat=${lat}&lon=${lng}&zoom=18&addressdetails=1`
      );
      const data = await response.json();

      if (data.address?.suburb) return data.address.suburb;
      if (data.address?.neighbourhood) return data.address.neighbourhood;
      if (data.address?.quarter) return data.address.quarter;
      if (data.address?.city_district) return data.address.city_district;
      if (data.address?.town) return data.address.town;
      if (data.address?.city) return data.address.city;

      return 'Sector no identificado';
    } catch (error) {
      console.error('Error en geocodificación inversa:', error);
      return 'Sector no identificado';
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>) => {
    setNuevaIncidencia({ ...nuevaIncidencia, [e.target.name]: e.target.value });
  };

  // Solo ejecutar en el cliente
  useEffect(() => {
    setIsClient(true);
    const getIncidencias = async () => {
      const response = await obtenerTodasIncidencias()
      console.log(response)
      const formatedResponse = response.map((incidencia: any) => {
        let evento = ''
        switch (incidencia.id_evento) {
          case 1:
            evento = 'Delito';
            break;
          case 2:
            evento = 'Accidente';
            break;
          case 3:
            evento = 'Emergencia';
            break;
          case 4:
            evento = 'Vandalismo';
            break;
          case 5:
            evento = 'Otro';
            break;
          default:
            evento = incidencia.id_evento ?? 'Desconocido';
        }

        let estado_evento = ''
        switch (incidencia.id_estado_evento) {
          case 1:
            estado_evento = 'Pendiente';
            break;
          case 2:
            estado_evento = 'En proceso';
            break;
          case 3:
            estado_evento = 'Resuelto';
            break;
          case 4:
            estado_evento = 'Cerrado';
            break;
          default:
            estado_evento = incidencia.id_estado_evento ?? 'Desconocido';
        }
        return ({
          id: incidencia.id,
          tipo: evento,
          descripcion: incidencia.descripcion,
          ubicacion: incidencia.latitud + ", " + incidencia.longitud,
          fecha: incidencia.fecha_hora,
          estado: estado_evento
        })
      })
      setIncidencias(formatedResponse);
      console.log(incidencias)
    }
    getIncidencias()
  }, []);

  // Inicializar el mapa de forma segura
  useEffect(() => {
    if (!isClient || !mapRef.current || mapInstance) return;

    const initMap = async () => {
      try {
        const Leaflet = await loadLeaflet();
        if (!Leaflet) {
          setMapError(true);
          return;
        }

        // Crear el mapa
        const map = Leaflet.map(mapRef.current!).setView([9.73, -63.18], 15);
        mapInstance = map;

        // Agregar capa base
        Leaflet.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
          attribution: '&copy; OpenStreetMap contributors'
        }).addTo(map);

        // Manejar clics
        map.on('click', async (e: any) => {
          const { lat, lng } = e.latlng;

          // Limpiar capas anteriores
          map.eachLayer((layer: any) => {
            if (!(layer instanceof Leaflet.TileLayer)) {
              map.removeLayer(layer);
            }
          });

          // Crear marcador
          Leaflet.marker([lat, lng]).addTo(map);

          // Obtener sector
          setIsProcessing(true);
          const sectorName = await reverseGeocode(lat, lng);
          setIsProcessing(false);

          setFormData(prev => ({
            ...prev,
            coordenadas: [lat, lng],
            sector: sectorName,
            nombre: sectorName !== 'Sector no identificado' ? `Cuadrante - ${sectorName}` : prev.nombre
          }));
        });

      } catch (error) {
        console.error('Error al inicializar el mapa:', error);
        setMapError(true);
      }
    };

    initMap();

    return () => {
      if (mapInstance) {
        mapInstance.remove();
        mapInstance = null;
      }
    };
  }, [isClient]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (nuevaIncidencia.descripcion && nuevaIncidencia.ubicacion) {
      setIncidencias([
        ...incidencias,
        { ...nuevaIncidencia, id: Date.now() }
      ]);
      setNuevaIncidencia({
        tipo: 'Delito',
        descripcion: '',
        ubicacion: '',
        fecha: '',
        estado: 'Pendiente'
      });
      // const response = await crearIncidente(
      //   {
      //     id_evento: 1,
      //     descripcion: e.descripcion,
      //     fecha_hora:,
      //     id_estado_evento?:,
      //     latitud:,
      //     longitud:,
      //   }
      // );
      console.log(e)
    }
  };

  return (
    // ✅ ESTRUCTURA SIMPLE: Solo un div con padding
    <div className="p-4 md:p-6">
      <div className="max-w-4xl mx-auto">
        <div className="bg-white rounded-xl shadow-lg overflow-hidden">
          <div className="p-4 md:p-6">
            {/* Formulario de registro */}
            <div className="mb-8">
              <h2 className="text-lg md:text-xl font-bold text-emerald-700 mb-4">
                Registrar Nueva Incidencia
              </h2>
              <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                  <label htmlFor="tipo" className="block font-medium text-gray-700 mb-2 text-sm md:text-base">
                    Tipo de Evento:
                  </label>
                  <select
                    id="tipo"
                    name="tipo"
                    value={nuevaIncidencia.tipo}
                    onChange={handleChange}
                    className="w-full px-3 py-2 md:px-4 md:py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 transition duration-200 bg-white text-sm md:text-base"
                  >
                    <option value="Delito">Delito</option>
                    <option value="Accidente">Accidente</option>
                    <option value="Emergencia">Emergencia</option>
                    <option value="Vandalismo">Vandalismo</option>
                    <option value="Otro">Otro</option>
                  </select>
                </div>

                <div>
                  <label htmlFor="descripcion" className="block font-medium text-gray-700 mb-2 text-sm md:text-base">
                    Descripción:
                  </label>
                  <textarea
                    id="descripcion"
                    name="descripcion"
                    value={nuevaIncidencia.descripcion}
                    onChange={handleChange}
                    rows={3}
                    placeholder="Ej. Robo a mano armada en la Av. Bolívar..."
                    className="w-full px-3 py-2 md:px-4 md:py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 transition duration-200 text-sm md:text-base"
                  ></textarea>
                </div>

                <div>
                  <label htmlFor="ubicacion" className="block font-medium text-gray-700 mb-2 text-sm md:text-base">
                    Ubicación (coordenadas o cuadrante):
                  </label>
                  <div className="w-full h-80 md:h-96 rounded-lg overflow-hidden border border-gray-300 relative">
                    <div ref={mapRef} className="w-full h-full cursor-crosshair bg-gray-100">
                      {!mapInstance && !mapError && (
                        <div className="w-full h-full flex items-center justify-center">
                          <p className="text-gray-500">Cargando mapa...</p>
                        </div>
                      )}
                    </div>
                    {isProcessing && (
                      <div className="absolute inset-0 bg-black bg-opacity-50 flex items-center justify-center">
                        <div className="text-white text-center">
                          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-white mx-auto mb-2"></div>
                          <p>Obteniendo información del sector...</p>
                        </div>
                      </div>
                    )}
                  </div>
                </div>

                <div>
                  <label htmlFor="fecha" className="block font-medium text-gray-700 mb-2 text-sm md:text-base">
                    Fecha y Hora:
                  </label>
                  <input
                    type="datetime-local"
                    id="fecha"
                    name="fecha"
                    value={nuevaIncidencia.fecha}
                    onChange={handleChange}
                    className="w-full px-3 py-2 md:px-4 md:py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 transition duration-200 text-sm md:text-base"
                  />
                </div>

                <div>
                  <label htmlFor="estado" className="block font-medium text-gray-700 mb-2 text-sm md:text-base">
                    Estado del Evento:
                  </label>
                  <select
                    id="estado"
                    name="estado"
                    value={nuevaIncidencia.estado}
                    onChange={handleChange}
                    className="w-full px-3 py-2 md:px-4 md:py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 transition duration-200 bg-white text-sm md:text-base"
                  >
                    <option value="Pendiente">Pendiente</option>
                    <option value="En proceso">En proceso</option>
                    <option value="Resuelto">Resuelto</option>
                  </select>
                </div>

                <button
                  type="submit"
                  className="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-semibold py-2 md:py-3 px-4 rounded-lg transition duration-200 shadow-md hover:shadow-lg text-sm md:text-base"
                >
                  Registrar Incidencia
                </button>
              </form>
            </div>

            {/* Historial de incidencias */}
            <div className="incidencias">
              <h2 className="text-lg md:text-xl font-bold text-emerald-700 mb-4">
                Historial de Incidencias
              </h2>

              {incidencias.length === 0 ? (
                <div className="text-center py-8 text-gray-500">
                  <p className="text-sm md:text-base">No hay incidencias registradas</p>
                </div>
              ) : (
                <div className="space-y-3">
                  {incidencias.map(incidencia => (
                    <div
                      key={incidencia.id}
                      className="bg-emerald-50 p-3 md:p-4 rounded-lg border-l-4 border-emerald-600"
                    >
                      <div className="space-y-1">
                        <div>
                          <strong className="text-emerald-700">Tipo:</strong> {incidencia.tipo}
                        </div>
                        <div>
                          <strong className="text-emerald-700">Estado:</strong> {incidencia.estado}
                        </div>
                        <div>
                          <strong className="text-emerald-700">Ubicación:</strong>
                          <a href='#'
                            className='text-green-700 underline'
                            onClick={(e) => {
                              e.preventDefault()
                              console.log("Incidence location clicked:", incidencia.ubicacion)
                            }}
                          >
                            {" " + incidencia.ubicacion}
                          </a>
                        </div>
                        <div>
                          <strong className="text-emerald-700">Fecha:</strong> {incidencia.fecha}
                        </div>
                        <div className="text-gray-700 mt-2">
                          {incidencia.descripcion}
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}