package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/natanvictors/pokerepl/internal"
)

type config struct {
	Next     string
	Previous string
	cache    internal.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func cleanInput(text string) []string {
	cleanString := strings.Fields(strings.TrimSpace(text))
	for i, word := range cleanString {
		cleanString[i] = strings.ToLower(word)
	}
	return cleanString
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandMap(cfg *config) error {
	url := cfg.Next

	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0"
	}

	if data, ok := cfg.cache.Get(url); ok {
		var locationArea LocationArea
		if err := json.Unmarshal(data, &locationArea); err != nil {
			return err
		}

		for _, area := range locationArea.Results {
			fmt.Println(area.Name)
		}
		cfg.Next = locationArea.Next
		cfg.Previous = locationArea.Previous

		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	res.Body.Close()
	var locationArea LocationArea
	err = json.Unmarshal(data, &locationArea)
	if err != nil {
		return err
	}
	for _, area := range locationArea.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous
	return nil
}

func commandMapb(cfg *config) error {
	url := cfg.Previous
	if url == "" {
		fmt.Println("You're already on the first page!")
	}

	if data, ok := cfg.cache.Get(url); ok {
		var locationArea LocationArea
		if err := json.Unmarshal(data, &locationArea); err != nil {
			return err
		}
		for _, area := range locationArea.Results {
			fmt.Println(area.Name)
		}

		cfg.Next = locationArea.Next
		cfg.Previous = locationArea.Previous

		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	res.Body.Close()

	var locationArea LocationArea
	err = json.Unmarshal(data, &locationArea)
	if err != nil {
		return err
	}

	for _, location := range locationArea.Results {
		fmt.Println(location.Name)
	}

	cfg.Next = locationArea.Next
	cfg.Previous = locationArea.Previous

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Placeholder",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Placeholder",
			callback:    commandMapb,
		},
	}
}

func main() {
	config := &config{
		cache: internal.NewCache(5 * time.Second),
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := cleanInput(input)
		if len(clean) == 0 {
			continue
		}
		commandLine := clean[0]
		command, ok := getCommands()[commandLine]
		if ok {
			command.callback(config)
		} else {
			fmt.Println("Unknown command")
		}
	}
}
