package utilities

import (
	"os"
	"os/exec"

	"github.com/gofiber/fiber/v2"
)

func ReadFile(ctx *fiber.Ctx, path string) (*[]byte, error) {
	// implement logic to get file by uuid
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return  &content, nil
}

func ExtractTextFromPdf(path string) (string, error) {
	cmd := exec.Command("pdftotext", path, "-")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return string(output), nil
}
