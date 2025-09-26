package utils

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)		

func UploadProfile(studentID string, imageURL string) error {
	commaIndex := strings.Index(imageURL, ",")
	if commaIndex != -1 {
    	imageURL = imageURL[commaIndex+1:]
	}

	data, err := base64.StdEncoding.DecodeString(imageURL)
	if err != nil {
		return err
	}

	uploadPath := filepath.Join("uploads", "profiles")
	err = os.MkdirAll(uploadPath, os.ModePerm) // สร้างโฟลเดอร์ถ้าไม่มี
	if err != nil {
		return fmt.Errorf("create directory failed: %v", err)
	}

	fileName :=  studentID + ".png"
	fullPath := filepath.Join(uploadPath, fileName)

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return err
	}

	return nil
}