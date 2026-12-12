package data

import (
	"encoding/json"
	"fmt"
)

type GradeRecord struct {
	Semester   int     `json:"semester"`
	CourseCode string  `json:"course_code"`
	Grade      string  `json:"grade"`
	Points     float64 `json:"points"`
}

func LoadGrades() (map[string][]GradeRecord, error) {
	var sample struct {
		Grades map[string][]GradeRecord `json:"grades"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load grades: %w", err)
	}
	return sample.Grades, nil
}
