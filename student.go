package main

var students = []*Student{}

type Student struct {
	Id    string
	Name  string
	Grade int32
}

func GetStudents() []*Student {
	return students
}

func SelectStudent(id string) *Student {
	for _, each := range students {
		if each.Id == id {
			return each
		}
	}

	return nil
}

func init() {
	students = append(students, &Student{Id: "s01", Name: "Lanang", Grade: 3})
	students = append(students, &Student{Id: "s02", Name: "Jaler", Grade: 2})
	students = append(students, &Student{Id: "s03", Name: "Kakung", Grade: 3})
}
