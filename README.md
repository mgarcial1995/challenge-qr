# Coding Challenge – QR Decomposition + Statistics  
**Microservicios: Go + Node + React + Docker Compose**

Este proyecto implementa un sistema distribuido compuesto por dos microservicios:

1. **Go QR Service**  
   - Recibe una matriz  
   - Calcula su **descomposición QR**  
   - (Opcional) Llama al microservicio de estadísticas  
   - Protegido con **JWT**

2. **Node Stats Service**  
   - Recibe matrices Q y R  
   - Calcula estadísticas matemáticas (máx, mín, suma, promedio, diagonal)  
   - Protegido con **JWT**

3. **Frontend React**  
   - Permite ingresar una matriz, obtener el token y consumir los servicios  
   - UI simple para ver Q, R y estadísticas

Todo está orquestado con Docker Compose.

---

# 📦 Arquitectura
