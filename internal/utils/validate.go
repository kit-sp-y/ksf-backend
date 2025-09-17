package utils

import (
    "regexp"
)

func IsValidEmail(email string) bool {
    emailRegex := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
    return regexp.MustCompile(emailRegex).MatchString(email)
}

func IsValidPhoneNumber(phone string) bool {
    phoneRegex := `^\d{10}$`
    return regexp.MustCompile(phoneRegex).MatchString(phone)
}

func IsValidStudentID(studentID string) bool {
    studentIDRegex := `^\d{10}$`
    return regexp.MustCompile(studentIDRegex).MatchString(studentID)
}

