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
| `01-Fundamentos/` | 🔤 Primeros pasos y E/S | `bufio.Reader`, `strconv.Atoi`, retornos `(valor, error)` y lógica condicional |
| `02-Arrays-Slices/` | 🍕 Rebanadas y memoria | Arrays fijos vs. *slices*, `len` vs. `cap`, `make`, `append` y *slicing* |
| `03-Maps/` | 🗝️ Diccionarios clave-valor | Lectura/escritura, comprobación segura con `ok` y `delete` |
| `04-Structs/` | 🚀 Almacenar datos de un usuario | `u2.` para agregar datos, Un struct anidado con otro struct y comparación de structs `==` |
| `05-Funciones y Métodos` | 😊 Creación de funciones | `newuser()` para crear un usuario con datos de él, y función `Disabled()` para poner en estado inactivo a cualquier usuario creado |
| `06-Punteros` | 👆 Asignar un puntero | `*User` para crear un puntero a una variable en este caso user `&User` Para obtener la dirección de memoria de esa variable |
| `07-Practica de calculadora` | 🧮 Creación de una calculadora | Se puso a prueba mucho de los conocimientos aprendidos en este repositorio para hacer una calculadora sencilla |
| `08-Interfaces` | 👌 Usar una misma función para dos envíos de mensajes con diferente remitente | Se enviaron dos diferentes mensajes uno con email con la función `NotifierEmail` y otro con proveedor de SMS con la función `NotifierSMS`, se usaron las interfaces para enviar el mismo mensaje pero con diferente información de remitente con la función `NotificarUsuario`|
| `09-Packages y Modulos` | 🚚 Se crearon dos diferentes packages | Con los packages se crearon dos archivos nombre.go uno donde se tenia la función `NuevoUsuario` que solo se podía usar en ese package model y otro con el package main donde se iba a ejecutar el código con la `func main()` y se probo el funcionamiento de escribir variables con la primera letra mayúscula para ser publicas y con la primera minúscula para privadas |

---

## 🎮 Cómo ponerlo a funcionar

Entra a la carpeta del reto y dale vida desde la terminal:

```bash
cd 03-maps
go run main.go
