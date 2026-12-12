package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

type Role string

const (
	Student  Role = "student"
	Lecturer Role = "lecturer"
)

type Account struct {
	Username        string   `json:"username"`
	Passphrase      string   `json:"passphrase"`
	Role            Role     `json:"role"`
	Name            string   `json:"name"`
	ID              string   `json:"id"`
	Program         string   `json:"program"`
	Semester        int      `json:"semester"`
	TeachingCourses []string `json:"teaching_courses"`
}

//go:embed sample.json
var sampleJSON []byte

func LoadAccounts() ([]Account, error) {
	var sample struct {
		Accounts []Account `json:"accounts"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load demo accounts: %w", err)
	}
	return sample.Accounts, nil
}

type Section struct {
	Code  string `json:"code"`
	Day   string `json:"day"`
	Start string `json:"start"`
	End   string `json:"end"`
	Room  string `json:"room"`
	Open  bool   `json:"open"`
}

type Course struct {
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Credits  int       `json:"credits"`
	Sections []Section `json:"sections"`
}

func LoadCourses() ([]Course, error) {
	var sample struct {
		Courses []Course `json:"courses"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load courses: %w", err)
	}
	sort.Slice(sample.Courses, func(i, j int) bool {
		return sample.Courses[i].Code < sample.Courses[j].Code
	})
	for i := range sample.Courses {
		sort.Slice(sample.Courses[i].Sections, func(a, b int) bool {
			return sample.Courses[i].Sections[a].Code < sample.Courses[i].Sections[b].Code
		})
	}
	return sample.Courses, nil
}

func LoadEnrollments() (map[string][]string, error) {
	var sample struct {
		Enrolled map[string][]string `json:"enrolled"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load enrollments: %w", err)
	}
	return sample.Enrolled, nil
}

type AttendanceRecord struct {
	CourseCode string `json:"course_code"`
	Attended   int    `json:"attended"`
	Held       int    `json:"held"`
}

func LoadAttendance() (map[string][]AttendanceRecord, error) {
	var sample struct {
		Attendance map[string][]AttendanceRecord `json:"attendance"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load attendance: %w", err)
	}
	return sample.Attendance, nil
}
