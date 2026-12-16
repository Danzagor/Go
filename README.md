# 🐹✨ Go Lab: De Cero a Gopher

> *"Cada línea que compila hoy es un paso más cerca de dominar el código mañana."*

Bienvenido a mi bitácora personal de **Go (Golang)** 🎯. Aquí guardo mis experimentos de consola, tropiezos resueltos, mini-retos y avances mientras construyo bases sólidas paso a paso.

---

## ⚡ Cuartel General (Entorno)

* 🐧 **Sistema:** Linux vía WSL en Windows
* 💻 **Editor:** Visual Studio Code + Terminal integrada
* 🌿 **Control de versiones:** Git (¡porque todo buen experimento merece su *commit*!)
* 📦 **Organización:** Módulos con `go.mod` y carpetas numeradas

---

## 🗺️ Mapa del Tesoro (Carpetas)

| 📁 Carpeta | 🎯 Misión | 🧠 Trucos y conceptos entrenados |
| :--- | :--- | :--- |
| `01-fundamentos/` | 🔤 Primeros pasos y E/S | `bufio.Reader`, `strconv.Atoi`, retornos `(valor, error)` y lógica condicional |
| `02-arrays-slices/` | 🍕 Rebanadas y memoria | Arrays fijos vs. *slices*, `len` vs. `cap`, `make`, `append` y *slicing* |
| `03-maps/` | 🗝️ Diccionarios clave-valor | Lectura/escritura, comprobación segura con `ok` y `delete` |
| `04-structs/` | 🚀 Almacenar datos de un usuario | `u2.` para agregar datos, Un struct anidado con otro struct y comparación de structs `==` |
| `05-funciones y métodos` | 😊 Creación de funciones | `newuser()` para crear un usuario con datos de él, y función `Disabled()` para poner en estado inactivo a cualquier usuario creado |
| `06-Punteros` | 👆 Asignar un puntero | `*User` para crear un puntero a una variable en este caso user `&User` Para obtener la dirección de memoria de esa variable |
| `07-Practica de calculadora` | 🧮 Creación de una calculadora | Se puso a prueba mucho de los conocimientos aprendidos en este repositorio para hacer una calculadora sencilla |

---

## 🎮 Cómo ponerlo a funcionar

Entra a la carpeta del reto y dale vida desde la terminal:

```bash
cd 03-maps
go run main.go
