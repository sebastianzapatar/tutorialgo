package hospital // Mismo nombre que la carpeta

// El Struct y sus campos empiezan con Mayúscula
type Medico struct {
    Nombre       string
    Especialidad string
    Turno        string
    // Si tuviéramos 'salario int', sería invisible afuera
}

// Función pública que retorna un Medico
func NuevoMedico(n, e, t string) Medico {
    return Medico{
        Nombre:       n,
        Especialidad: e,
        Turno:        t,
    }
}