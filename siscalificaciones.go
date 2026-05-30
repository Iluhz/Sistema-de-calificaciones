package main

import (
	"fmt"
)

const (
	aprobado   = 6.0
	asisMinima = 75
)

func main() {

	type Estudiante struct {
		nombre string
		calif  [5]float64
		asis   int
	}

	var estudiantes [10]Estudiante
	estudiantes[0] = Estudiante{"Yuya", [5]float64{9.5, 9.2, 9.8, 9.1, 9.4}, 95}
	estudiantes[1] = Estudiante{"Kaifan", [5]float64{7.0, 6.5, 7.2, 6.8, 7.5}, 80}
	estudiantes[2] = Estudiante{"Panawinas", [5]float64{8.0, 7.5, 6.9, 7.2, 7.8}, 65}
	estudiantes[3] = Estudiante{"Bambi", [5]float64{4.2, 3.8, 5.0, 4.5, 4.8}, 70}
	estudiantes[4] = Estudiante{"Bella", [5]float64{8.5, 8.8, 9.0, 8.2, 8.7}, 90}
	estudiantes[5] = Estudiante{"Chuchu", [5]float64{5.5, 4.9, 5.8, 5.2, 5.0}, 85}
	estudiantes[6] = Estudiante{"Frodo", [5]float64{9.1, 8.9, 9.3, 9.0, 8.8}, 98}
	estudiantes[7] = Estudiante{"Trevor", [5]float64{6.0, 6.5, 5.8, 6.2, 6.4}, 72}
	estudiantes[8] = Estudiante{"Gregoryo", [5]float64{7.8, 8.1, 7.5, 8.3, 7.9}, 85}
	estudiantes[9] = Estudiante{"Amy", [5]float64{5.0, 4.5, 5.5, 4.8, 5.2}, 40}

	fmt.Println("=== SISTEMA DE CALIFICACIONES ===")
	aprobados := 0
	var mejorPromedio float64 = 0
	var peorPromedio float64 = 11
	mejorName := ""
	peorName := ""
	sumGen := 0.0

	for _, est := range estudiantes {
		var suma float64
		for i := 0; i < 5; i++ {
			suma += est.calif[i]
		}
		var promedio float64 = suma / 5

		var estado string
		if promedio >= aprobado {
			if est.asis >= asisMinima {
				if promedio >= 9.0 {
					estado = "Excelente"
				} else {
					estado = "Aprobado"
				}
			} else {
				estado = "Aprobado con baja asistencia"
			}
		} else {
			estado = "Reprobado"
		}

		switch estado {
		case "Excelente":
			fmt.Println(est.nombre + ": Excelente")
		case "Aprobado":
			fmt.Println(est.nombre + ": Aprobado")
		case "Aprobado con baja asistencia":
			fmt.Println(est.nombre + ": Aprobado con baja asistencia")
		default:
			fmt.Println(est.nombre + ": Reprobado")
		}

		sumGen += promedio
		if promedio >= aprobado {
			aprobados++
		}
		if promedio > float64(mejorPromedio) {
			mejorPromedio = promedio
			mejorName = est.nombre
		}
		if promedio < float64(peorPromedio) {
			peorPromedio = promedio
			peorName = est.nombre
		}
	}

	promedioGen := sumGen
	i := 0
	for i < 1 {
		promedioGen = sumGen / 10
		i++
	}

	fmt.Println("\n=== ESTADÍSTICAS ===")
	fmt.Printf("Promedio general: %.1f\n", promedioGen)
	fmt.Printf("Mejor calificación: %.1f ("+mejorName+")\n", mejorPromedio)
	fmt.Printf("Peor calificación: %.1f ("+peorName+")\n", peorPromedio)
	fmt.Printf("Aprobados: %.0f%%\n", float64(aprobados)/10*100)
}
