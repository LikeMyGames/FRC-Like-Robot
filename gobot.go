package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type (
	Command struct {
		Action           func()
		ShortDescription string
		LongDescription  string
	}

	Settings struct {
		Name         string `json:"Name"`
		Version      string `json:"Version"`
		RobotIP      string `json:"RobotIP"`
		TeamNum      uint8  `json:"TeamNum"`
		Architecture string `json:"Architecture"`
		EntranceFile string `json:"EntranceFile"`
		Port         uint   `json:"Port"`
	}

	Hierarchy struct {
		Files   []File       `json:"files"`
		Folders []*Hierarchy `json:"folders"`
	}

	File struct {
		Name string `json:"name"`
		Data string `json:"data"`
	}
)

var targetGOOS string
var targetGOARCH string

func init() {
	flag.StringVar(&targetGOOS, "goos", "linux", "the target operating system for the build")
	flag.StringVar(&targetGOARCH, "goarch", "arm64", "the target system architecture for the build")
}

func main() {
	flag.Parse()

	args := flag.Args()

	cmds := map[string]Command{
		"create": {
			Action: func() {
				if len(args) == 1 {
					fmt.Println("The create command takes an argument as the name of the project")
					os.Exit(0)
				}
				NewProject(args[1])
			},
			ShortDescription: "A command that take the next provided argument and creates a new gobot project with that name",
			LongDescription:  "",
		},
		"deploy": {
			Action: func() {
				CompileProject()
				TransferExeToRobot()
			},
			ShortDescription: "A command that compiles the code into an exe and sends it to the robot to be executed",
			LongDescription:  "",
		},
		"compile": {
			Action: func() {
				CompileProject()
			},
			ShortDescription: "A command that compiles the gobot project into a linux .exe file",
			LongDescription:  "",
		},
		"send": {
			Action: func() {
				TransferExeToRobot()
			},
			ShortDescription: "A command that sends a compiled linux .exe file to the robot",
			LongDescription:  "",
		},
		"debug": {
			Action: func() {
				DebugProject()
			},
			ShortDescription: "A command that builds the project for the current OS and runs it",
			LongDescription:  "Builds the project for the device's OS. For example, running this command on a windows/amd64 computer will create and run a bin.temp.exe file",
		},
		"new": {
			Action: func() {
				NewFromTemplate(args[1], args[2])
			},
			ShortDescription: "A command that allow for the creation of new files from templates",
			LongDescription: `command: 
			subsystem: `,
		},
	}

	if args[0] == "help" {
		if len(args) > 1 {
			for _, v := range args[1:] {
				cmd := cmds[v]
				if cmd.LongDescription == "" {
					fmt.Printf("%s\t %s\n", v, cmd.ShortDescription)
				} else {
					fmt.Printf("%s\t %s\n", v, cmd.LongDescription)
				}
			}
		} else {
			for i, v := range cmds {
				fmt.Printf("%s\t %s\n", i, v.ShortDescription)
			}
		}
	} else {
		for i, v := range cmds {
			if i == args[0] {
				v.Action()
				return
			}
		}
		fmt.Println("The command that you are trying to use does not exist, try using <help> to learn what commands area available")
	}

}

func NewProject(name string) {
	settings := Settings{
		Name:         name,
		TeamNum:      1,
		Version:      "0.0.0",
		Architecture: "Stated",
		EntranceFile: "main.go",
		Port:         5000,
	}

	// ./{project-name}/
	os.Mkdir(settings.Name, os.ModeDir)

	// ./project.json file
	file, _ := os.Create(fmt.Sprintf("./%s/project.json", settings.Name))
	data, _ := json.MarshalIndent(settings, "", "\t")
	file.Write(data)

	// main.go file
	file, _ = os.Create(fmt.Sprintf("./%s/main.go", settings.Name))
	resp, err := http.Get("https://raw.githubusercontent.com/LikeMyGames/FRC-Like-Robot/refs/heads/main/main.go_template.txt")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprint("Error: Received non-OK status code:", resp.StatusCode))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprint("Error reading response body:", err))
	}

	file.WriteString(string(body))
	file.Close()

	// constants.go
	os.Mkdir(fmt.Sprintf("./%s/constants", settings.Name), os.ModeDir)
	file, _ = os.Create(fmt.Sprintf("./%s/constants/constants.go", settings.Name))
	resp, err = http.Get("https://raw.githubusercontent.com/LikeMyGames/FRC-Like-Robot/refs/heads/main/constants.go_template.txt")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprint("Error: Received non-OK status code:", resp.StatusCode))
	}

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprint("Error reading response body:", err))
	}

	file.WriteString(string(body))
	file.Close()

	err = os.Chdir(fmt.Sprintf("./%s", settings.Name))
	if err != nil {
		panic(err)
	}

	// go.mod
	if err = exec.Command("go", "mod", "init", settings.Name).Run(); err != nil {
		panic(fmt.Sprint("Could not create go.mod file:", err.Error()))
	}

	exec.Command("go", "get", "github.com/LikeMyGames/FRC-Like-Robot/gobot@0.0.0").Run()
	exec.Command("go", "get", "github.com/LikeMyGames/FRC-Like-Robot/gobot/robot@0.0.0").Run()
	exec.Command("go", "get", "github.com/LikeMyGames/FRC-Like-Robot/gobot/constants@0.0.0").Run()
	exec.Command("go", "get", "github.com/LikeMyGames/FRC-Like-Robot/gobot/conn@0.0.0").Run()

	cmd := exec.Command("go", "mod", "tidy")
	fmt.Println(cmd.Path)
	fmt.Println(cmd.Args)
	fmt.Println(os.Getwd())

	// adding dependencies to src/go.mod
	out, err := cmd.CombinedOutput()
	// if  err != nil {
	// 	// panic(fmt.Sprint("Coult not create dependency in go.mod file:", err))
	// }
	fmt.Println(string(out), err)
}

func CompileProject() {
	fmt.Printf("Building for: %s/%s\n", targetGOOS, targetGOARCH)

	fileData, err := os.ReadFile("project.json")
	if err != nil {
		fmt.Println("Could not find files necessary for Gobot project compilation. Make sure you are in a valid Gobot project directory.")
		return
	}
	data := Settings{}
	err = json.Unmarshal(fileData, &data)
	if err != nil {
		fmt.Println("Could not read contents of project.json file correctly. Make sure you are in a valid Gobot project directory.")
		return
	}

	curGOOS := runtime.GOOS
	curGOARCH := runtime.GOARCH
	cmd := exec.Command("go", "env", "-w", fmt.Sprintf("GOOS=%s", targetGOOS), fmt.Sprintf("GOARCH=%s", targetGOARCH), "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		panic(err)
	}

	defer func() {
		fmt.Printf("Reverting system to: %s/%s\n", curGOOS, curGOARCH)
		cmd := exec.Command("go", "env", "-w", fmt.Sprintf("GOOS=%s", curGOOS), fmt.Sprintf("GOARCH=%s", curGOARCH), "CGO_ENABLED=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			panic(err)
		}
	}()

	cmd = exec.Command("go", "build", "-v", "-o", ".build/bin.exe", data.EntranceFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		panic(err)
	}

	fmt.Println("Build Complete")
}

func TransferExeToRobot() {
	fileData, err := os.ReadFile("project.json")
	if err != nil {
		fmt.Println("Could not find files necessary for Gobot project compilation. Make sure you are in a valid Gobot project directory.")
		return
	}
	data := Settings{}
	err = json.Unmarshal(fileData, &data)
	if err != nil {
		fmt.Println("Could not read contents of project.json file correctly. Make sure you are in a valid Gobot project directory.")
		return
	}

	wd, err := os.Getwd()
	buildPath := filepath.Join(wd, ".build", "bin.exe")
	if err != nil {
		fmt.Println("Could not get working directory of command execution")
	}

	// sending dependency files (paths, etc.) to robot
	_, err = os.ReadDir("./deploy")
	if err != nil {
		os.Mkdir("./deploy", os.ModeDir)
	}

	hierarchy := recursiveDirRead("./deploy")

	encodedData, err := json.MarshalIndent(hierarchy, "", "\t")
	if err != nil {
		panic(err)
	}

	conn2, err := net.Dial("tcp", fmt.Sprintf("%s:%v", data.RobotIP, 5050))

	io.Copy(conn2, bytes.NewBufferString(string(encodedData)))

	// sending robot code to robot
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%v", data.RobotIP, data.Port)) // Replace localhost with server IP
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	sourceFile, err := os.Open(buildPath)
	if err != nil {
		fmt.Println("Error opening source file:", err)
		return
	}
	defer sourceFile.Close()

	bytesSent, err := io.Copy(conn, sourceFile)
	if err != nil {
		fmt.Println("Error sending data:", err)
		return
	}
	fmt.Printf("Sent %d bytes from %s\n", bytesSent, buildPath)
}

func recursiveDirRead(dir string) *Hierarchy {
	entrys, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}

	hierarchy := new(Hierarchy)

	for _, v := range entrys {
		name := fmt.Sprintf("%s/%s", dir, v.Name())
		if v.IsDir() {
			hierarchy.Folders = append(hierarchy.Folders, recursiveDirRead(name))
		} else {
			data, err := os.ReadFile(name)
			if err != nil {
				panic(err)
			}
			file := File{
				Name: name,
				Data: stringToBinary(string(data)),
			}
			hierarchy.Files = append(hierarchy.Files, file)
		}
	}

	return hierarchy
}

func stringToBinary(str string) string {
	buf := new(bytes.Buffer)
	for i := range len(str) {
		fmt.Fprintf(buf, "%08b", str[i])
	}

	return buf.String()
}

func DebugProject() {

	fileData, err := os.ReadFile("project.json")
	if err != nil {
		fmt.Println("Could not find files necessary for Gobot project compilation. Make sure you are in a valid Gobot project directory.")
		return
	}
	data := Settings{}
	err = json.Unmarshal(fileData, &data)
	if err != nil {
		fmt.Println("Could not read contents of project.json file correctly. Make sure you are in a valid Gobot project directory.")
		return
	}

	cmd := exec.Command("go", "build", "-v", "-x", "-o", ".build/bin.temp.exe", data.EntranceFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		panic(err)
	}

	defer func() {
		os.Remove("./.build/bin.temp.exe")
	}()

	cmd = exec.Command("./.build/bin.temp.exe")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		panic(err)
	}
}

func NewFromTemplate(fileType string, name string) {
	if _, err := os.ReadFile("project.json"); err != nil {
		fmt.Println("Please navigate to a Gobot project to add templates of any variety")
		return
	}
	switch fileType {
	case "command":
		CreateCommand(name)
	}
}

func CreateCommand(name string) {
	wg := new(sync.WaitGroup)

	file := new(os.File)
	var fileContents string

	wg.Go(func() {
		err := os.MkdirAll(fmt.Sprintf("./commands/%s", name), os.ModeDir)
		if err != nil {
			fmt.Println("Name must be a valid file path or name input")
		}

		file, err = os.Create(fmt.Sprintf("./commands/%s/%s.go", name, name))
		if err != nil {
			fmt.Println("Name must be a valid file path or name input")
		}
	})

	wg.Go(func() {
		resp, err := http.Get("https://raw.githubusercontent.com/LikeMyGames/FRC-Like-Robot/refs/heads/main/command_template.txt")
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			panic(fmt.Sprint("Error: Received non-OK status code:", resp.StatusCode))
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			panic(fmt.Sprint("Error reading response body:", err))
		}

		fileContents = string(data)
		fileContents = strings.ReplaceAll(fileContents, "${name}", name)
	})

	wg.Wait()

	file.WriteString(fileContents)
	file.Close()
}
