package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/natanvictors/pokerepl/internal"
)

var pokedex = map[string]Pokemon{}

type config struct {
	Next     string
	Previous string
	cache    internal.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func cleanInput(text string) []string {
	cleanString := strings.Fields(strings.TrimSpace(text))
	for i, word := range cleanString {
		cleanString[i] = strings.ToLower(word)
	}
	return cleanString
}

func commandExit(cfg *config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, param string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandMap(cfg *config, param string) error {
	url := cfg.Next

	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0"
	}

	if data, ok := cfg.cache.Get(url); ok {
		var locationArea LocationAreaList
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
	var locationArea LocationAreaList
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

func commandMapb(cfg *config, param string) error {
	url := cfg.Previous
	if url == "" {
		fmt.Println("You're already on the first page!")
	}

	if data, ok := cfg.cache.Get(url); ok {
		var locationArea LocationAreaList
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

	var locationArea LocationAreaList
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

func commandExplore(cfg *config, param string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + param

	if data, ok := cfg.cache.Get(url); ok {
		var location LocationArea

		if err := json.Unmarshal(data, &location); err != nil {
			return err
		}

		fmt.Println("Found pokemon:")
		for _, pokemon := range location.PokemonEncounters {
			fmt.Println(pokemon.Pokemon.Name)
		}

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

	var location LocationArea

	err = json.Unmarshal(data, &location)
	if err != nil {
		return err
	}

	fmt.Println("Found pokemon:")
	for _, pokemon := range location.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, param string) error {

	url := "https://pokeapi.co/api/v2/pokemon/" + param
	res, err := http.Get(url)
	if err != nil {
		return nil
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	var pokemon Pokemon

	if err := json.Unmarshal(data, &pokemon); err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at " + pokemon.Name + "...")
	catchRate := 255 - ((float64(pokemon.BaseExperience)-40)/595)*252

	if rand.Intn(252)+3 < int(catchRate) {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)

	}

	return nil
}

func commandInspect(cfg *config, param string) error {
	if _, ok := pokedex[param]; ok {
		pokemon := pokedex[param]
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Printf("Stats:\n")
		for _, stat := range pokemon.Stats {
			fmt.Printf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types: ")
		for _, cuzinho := range pokemon.Types {
			fmt.Printf(" - %s\n", cuzinho.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}

	return nil
}

func commandPokedex(cfg *config, param string) error {

	fmt.Println("Your Pokedex:")
	for k := range pokedex {
		fmt.Printf(" - %s\n", k)
	}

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
		"explore": {
			name:        "explore",
			description: "Placeholder",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Placeholder",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Placeholder",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Placeholder",
			callback:    commandPokedex,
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
		commandParam := ""
		if len(clean) == 0 {
			continue
		} else if len(clean) > 1 {
			commandParam = clean[1]
		}
		commandLine := clean[0]
		command, ok := getCommands()[commandLine]
		if ok {
			command.callback(config, commandParam)
		} else {
			fmt.Println("Unknown command")
		}
	}
}
