import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Interceptor para requests (agregar auth en futuro)
apiClient.interceptors.request.use(
  (config) => {
    // Aquí irá el token en futuro
    // const token = localStorage.getItem('token');
    // if (token) {
    //   config.headers.Authorization = `Bearer ${token}`;
    // }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Interceptor para responses (manejo de errores global)
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    // Manejo de errores global
    if (error.response) {
      // Error del servidor (4xx, 5xx)
      console.error('API Error:', error.response.data);
    } else if (error.request) {
      // Request hecho pero sin respuesta
      console.error('Network Error:', error.request);
    } else {
      // Error en setup del request
      console.error('Error:', error.message);
    }
    return Promise.reject(error);
  }
);
