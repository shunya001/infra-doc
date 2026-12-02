package generator

import (
	"encoding/json"
	"os"
	"text/template"
)



type DocumentData struct {
	Project          string `json:"project"`
	Hostname         string `json:"hostname"`
	OS               string `json:"os"`
	CPU              string `json:"cpu"`
	Memory           string `json:"memory"`
	Disk             string `json:"disk"`
	NetworkInterface string `json:"network_interface"`
	IPAddress        string `json:"ip_address"`
	Middleware       string `json:"middleware"`
	Procedure        string `json:"procedure"`
}

func GenerateFile(
	templatePath string,
	outputPath string,
	data DocumentData,
) error {
	tmpl, err := template.ParseFiles(templatePath)
	
	if err != nil {
		return err
	}

	file, err := os.Create(outputPath)
	
	if err != nil {
		return err
	}

	defer file.Close()

	err = tmpl.Execute(file, data)

	if err != nil {
		return err
	}

	return nil
}

func GetProcedure(middleware string) string {
	switch middleware {
		case "nginx":
			return `
sudo dnf install nginx -y
sudo systemctl enable nginx
sudo systemctl start nginx
	`
		case "apache":
			return `
sudo dnf install httpd -y
sudo systemctl enable httpd
sudo systemctl start httpd
	`
		default:
			return "manual installation"
	}
}

func GenerateJSON(
	outputPath string,
	data DocumentData,
) error {
	file, err := os.Create(
		outputPath,
	)

	if err != nil {
		return err
	}

	defer file.Close()

	encoder := json.NewEncoder(
		file,
	)

	encoder.SetIndent("", "  ")

	return encoder.Encode(data)
}

func ReadJSON(
	inputPath string,
) (DocumentData, error) {
	var data DocumentData
	file, err := os.Open(inputPath)

	if err != nil {
		return data, err
	}

	defer file.Close()

	decoder := json.NewDecoder(file)

	err = decoder.Decode(&data)

	return data, err
}