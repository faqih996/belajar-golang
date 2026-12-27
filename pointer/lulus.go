package main

import "fmt"

type Student struct {
	ID   int
	Name string
	GPA  float32
}

// method
func (student *Student) GraduateMethod() {
	student.Name = student.Name + " S.Kom"
}

func Lulus() {
	student := Student{1, "Faqih Syakir", 3.57}

	fmt.Println("Sebelum Graduate :", student.Name)

	Graduate(&student)
	// student.GraduateMethod()

	fmt.Println("Setelah Graduate :", student.Name)
	// fmt.Println("Setelah Graduate Method :", student.Name)
}

// function
func Graduate(student *Student) {
	student.Name = student.Name + " S.Kom"
}
