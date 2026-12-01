package functions

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var db *sql.DB

type Course struct {
	CourseCode string `json:"course_code"`
	Title      string `json:"title"`
}

type Courses []Course

func InitDb() error {
	err := godotenv.Load()
	if err != nil {
		return err
	}
	user := os.Getenv("USER")
	password := os.Getenv("PASSWORD")
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	database := os.Getenv("DATABASE")
	dataSource := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", user, password, host, port, database)
	db, err = sql.Open("mysql", dataSource)
	if err != nil {
		return err
	}
	return db.Ping()
}

func GetCourses(subj string) (Courses, error) {
	query := `
		SELECT course_code,
			   title
		FROM COURSES
		WHERE sgbi_code = '003210'
		AND subj_code = ?
	`
	data := Courses{}
	rows, err := db.Query(query, subj)
	if err != nil {
		return nil, err
	}
	var course_code, title string
	for rows.Next() {
		err := rows.Scan(&course_code, &title)
		if err != nil {
			return nil, err
		}
		data = append(data, Course{course_code, title})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

func GetSubjects() ([]string, error) {
	query := `
		SELECT subj_code
		FROM subjects
		WHERE sgbi_code = '003210'`
	var data []string
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	var subject string
	for rows.Next() {
		err := rows.Scan(&subject)
		if err != nil {
			return nil, err
		}
		data = append(data, subject)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return data, nil
}
