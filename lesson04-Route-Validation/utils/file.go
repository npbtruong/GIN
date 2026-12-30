package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"uuid"
)

var allowExtention = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

var allowMimeType = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
}

const maxFileSize = 5 << 20

func ValidateFile(fileHeader *multipart.FileHeader, uploadDir string) (string, error) {

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	// check extention file
	if !allowExtention[ext] {
		return "", errors.New("Un support file extention!") //New cho message tĩnh Errorf dùng cần chèn
	}
	// check file size , <<20 = 1^20 = 1MB
	if fileHeader.Size > maxFileSize {
		return "", errors.New("File is too large maximum 5MB")
	}

	// check file type
	file, err := fileHeader.Open()

	if err != nil {
		return "", errors.New("Cant not Open file")
	}

	defer file.Close()

	buffer := make([]byte, 512) //tạo một slice trống 512 byte để chứa phần đầu của file (thường chứa định dạng file), dùng cho việc kiểm tra loại file thật.
	_, err = file.Read(buffer)
	if err != nil {
		return "", errors.New("Cant not Read file")
	}

	mimeType := http.DetectContentType(buffer)
	if !allowMimeType[mimeType] {
		return "", fmt.Errorf("Un support Mime Type %s!", mimeType) //New cho message tĩnh Errorf dùng cần chèn
	}

	fileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", errors.New("Cant not create upload folder ")
	}

	filePath := filepath.Join(uploadDir, fileName) //"./upload"+"abc.jpg"

	if err := saveFile(fileHeader, filePath); err != nil {
		return "", err
	}

	return fileName, nil
}

func saveFile(fileHeader *multipart.FileHeader, uploadDir string) error {
	// mở file
	file, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	// tạo chỗ upload
	out, err := os.Create(uploadDir)
	if err != nil {
		return err
	}
	defer out.Close()

	// copy vào
	_, err = io.Copy(out, file)

	return nil
}
