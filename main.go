package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
)

type PlayerDBResponse struct {
	Code    string `json:"code"`
	Success bool   `json:"success"`
	Data    struct {
		Player struct {
			Username string `json:"username"`
		} `json:"player"`
	} `json:"data"`
}

func generateVariations(baseName string) []string {
	variations := []string{}
	baseName = strings.ToLower(baseName)

	variations = append(variations, baseName)

	for i := 1; i <= 9; i++ {
		variations = append(variations, fmt.Sprintf("%d%s", i, baseName))
	}

	for i := 1; i <= 9; i++ {
		variations = append(variations, fmt.Sprintf("%s%d", baseName, i))
	}

	variations = append(variations, "_"+baseName)
	variations = append(variations, baseName+"_")
	variations = append(variations, "_"+baseName+"_")
	variations = append(variations, "__"+baseName)
	variations = append(variations, baseName+"__")
	variations = append(variations, "__"+baseName+"__")

	for i := 1; i <= 9; i++ {
		variations = append(variations, fmt.Sprintf("%d_%s", i, baseName))
		variations = append(variations, fmt.Sprintf("%s_%d", baseName, i))
	}

	for i := 1; i <= 5; i++ {
		underscores := strings.Repeat("_", i)
		variations = append(variations, underscores+baseName)
		variations = append(variations, baseName+underscores)
	}

	mid := len(baseName) / 2
	if mid > 0 && mid < len(baseName) {
		splitVariation := baseName[:mid] + "_" + baseName[mid:]
		variations = append(variations, splitVariation)
	}

	if mid > 0 && mid < len(baseName) {
		variations = append(variations, baseName[:mid]+"__"+baseName[mid:])
		variations = append(variations, baseName[:mid]+"___"+baseName[mid:])
	}

	return variations
}

func checkNameAvailability(username string, debug bool) (bool, error) {
	client := &http.Client{Timeout: 5 * time.Second}

	url := fmt.Sprintf("https://playerdb.co/api/player/minecraft/%s", username)
	resp, err := client.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	var result PlayerDBResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return false, err
	}

	if result.Code == "player.found" && result.Success {
		return false, nil
	}

	return true, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Check for debug flag
	debug := false
	for _, arg := range os.Args[1:] {
		if arg == "-d" || arg == "-debug" {
			debug = true
			break
		}
	}

	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen, color.Bold)
	yellow := color.New(color.FgYellow)
	red := color.New(color.FgRed, color.Bold)
	white := color.New(color.FgWhite)

	cyan.Print("❯ Enter the base name (e.g., 'zuki'): ")
	input, _ := reader.ReadString('\n')
	baseName := strings.TrimSpace(input)

	if baseName == "" {
		red.Println("✗ Error: Please provide a name")
		return
	}

	baseName = strings.ToLower(baseName)

	yellow.Printf("\n⟳ Checking if '%s' is available...\n", baseName)
	available, err := checkNameAvailability(baseName, debug)
	if err != nil {
		red.Printf("✗ Error checking name: %v\n", err)
		return
	}

	if available {
		green.Printf("\n✓ '%s' is AVAILABLE!\n", baseName)
		return
	}

	yellow.Printf("✗ '%s' is taken. Generating variations...\n", baseName)
	variations := generateVariations(baseName)

	cyan.Printf("🔍 Checking %d name variations...\n", len(variations))

	if !debug {
		yellow.Print("Searching ")
	}

	availableNames := make([]string, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup

	spinnerChars := []string{"/", "-", "\\", "|"}
	spinnerIndex := 0

	stopSpinner := make(chan bool)
	go func() {
		for {
			select {
			case <-stopSpinner:
				return
			default:
				if !debug {
					fmt.Printf("\r%s ", spinnerChars[spinnerIndex%4])
					spinnerIndex++
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}()

	results := make(chan string, len(variations))

	for _, name := range variations {
		wg.Add(1)
		go func(nameToCheck string, index int) {
			defer wg.Done()

			if debug {
				white.Printf("[%d/%d] Checking '%s'... ", index+1, len(variations), nameToCheck)
			}

			available, err := checkNameAvailability(nameToCheck, debug)

			if err != nil {
				if debug {
					red.Printf("✗ Error: %v\n", err)
				}
				return
			}

			if available {
				if debug {
					green.Println("✓ AVAILABLE")
				}
				results <- nameToCheck
			} else {
				if debug {
					red.Println("✗ Taken")
				}
			}
		}(name, len(availableNames))
	}

	wg.Wait()
	close(results)

	stopSpinner <- true

	for name := range results {
		mu.Lock()
		availableNames = append(availableNames, name)
		mu.Unlock()
	}

	if !debug {
		fmt.Printf("\r       \r")
	}

	magenta := color.New(color.FgMagenta, color.Bold)

	fmt.Println()
	magenta.Println(strings.Repeat("═", 50))
	if len(availableNames) > 0 {
		green.Printf("✓ Found %d Available Name(s)\n", len(availableNames))
	} else {
		yellow.Printf("✗ No Available Names Found\n")
	}
	magenta.Println(strings.Repeat("═", 50))

	if len(availableNames) > 0 {
		fmt.Println()
		for _, name := range availableNames {
			green.Printf("  ✓ %s\n", name)
		}
	} else {
		yellow.Println("No available names found in the generated variations.")
	}
	fmt.Println()
}
