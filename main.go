package main

import ( 
    "fmt"
    "bufio"
    "os"
    "pokedex/repl"
    "pokedex/internal"
    "io"
    "encoding/json"
    "net/http"
    "time"
    "math/rand"
)

type commandConfig struct {
    Next        string
    Previous    string
    Area        string
    PokemonName string
}

type cliCommand struct {
    name        string
    description string
    callback    func() error
    config      *commandConfig
}

type Pokemon struct {
    id              float64
    name            string
    base_experience float64
    height          float64
    is_default      bool
    order           float64
    weight          float64
    stats           map[string]float64
    types           []string
}

var commands = map[string]cliCommand{
    "exit": {
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    },
}

var cache = pokecache.NewCache(60 * time.Second)

var userPokedex = map[string]Pokemon{}
 
func commandExit() error {
    fmt.Println("Closing the Pokedex... Goodbye!")
    os.Exit(0)
    return nil
}

func commandHelp() error {
    fmt.Println("Welcome to the Pokedex!")
    fmt.Printf("Usage:\n\n")
    for _, v := range commands {
        fmt.Printf("%s: %s\n", v.name, v.description)
    }
    return nil 
}

func commandExplore() error {
    area := commands["explore"].config.Area
    fmt.Printf("Exploring area %s...\n", area)

    url := "https://pokeapi.co/api/v2/location-area/" + area 
   
    results, err := fetchData(url)
    if err != nil {
        return err
    }

    encounters, ok := results["pokemon_encounters"].([]interface{})
    if ok {
    	fmt.Println("Found Pokemon:")
        for _, item := range encounters {
            itemMap, ok := item.(map[string]interface{})
            if ok {
                pokeItem, ok := itemMap["pokemon"].(map[string]interface{})
                if ok {
                    fmt.Println(pokeItem["name"])
                }
            }
        }
    }
    return nil
}

func commandCatch() error {
    pokemonName := commands["catch"].config.PokemonName
    url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName 
 
    results, err := fetchData(url)
    if err != nil {
        return err
    }
    pokemon := Pokemon {
        id:              results["id"].(float64),
        name:            results["name"].(string),
        base_experience: results["base_experience"].(float64),
        height:          results["height"].(float64),
        is_default:      results["is_default"].(bool),
        order:           results["order"].(float64),
        weight:          results["weight"].(float64), 
        stats:           make(map[string]float64),
        types:           []string{},
    }    
    for _, item := range results["stats"].([]interface{}) {
        statsItem, ok := item.(map[string]interface{})
        if ok {
            baseStat := statsItem["base_stat"].(float64)
            statItem, ok := statsItem["stat"].(map[string]interface{})
            if ok {
                statName := statItem["name"].(string)
                pokemon.stats[statName] = baseStat
            }
        }
    }
    
    for _, item := range results["types"].([]interface{}) {
        typesItem, ok := item.(map[string]interface{})
        if ok {
            typeItem, ok := typesItem["type"].(map[string]interface{})
            if ok {
                typeName := typeItem["name"].(string)
                pokemon.types = append(pokemon.types, typeName)
            } 
        }        
    }

    fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

    r := rand.New(rand.NewSource(time.Now().UnixNano()))
    roll := r.Intn(300)
    if roll >= int(pokemon.base_experience) {
        fmt.Printf("%s was caught!\n", pokemonName)
        userPokedex[pokemonName] = pokemon
        fmt.Println("You may now inspect it with the inspect command.")
    } else {
        fmt.Printf("%s escaped!\n", pokemonName)
    }
    return nil
}

func commandInspect() error {
    pokemonName := commands["inspect"].config.PokemonName 
    pokemon, ok := userPokedex[pokemonName]
    if !ok {
        fmt.Println("you have not caught that pokemon")
        return nil
    }
    fmt.Printf("Name: %s\n", pokemonName)
    fmt.Printf("Height: %v\n", int(pokemon.height))
    fmt.Printf("Weight: %v\n", int(pokemon.weight))
    fmt.Println("Stats:")
    fmt.Printf("  -hp: %v\n", int(pokemon.stats["hp"]))
    fmt.Printf("  -attack: %v\n", int(pokemon.stats["attack"]))
    fmt.Printf("  -defense: %v\n", int(pokemon.stats["defense"]))
    fmt.Printf("  -special-attack: %v\n", int(pokemon.stats["special-attack"]))
    fmt.Printf("  -special-defense: %v\n", int(pokemon.stats["special-defense"]))
    fmt.Printf("  -speed: %v\n", int(pokemon.stats["speed"]))
    fmt.Println("Types:")
    for _, item := range pokemon.types {
        fmt.Printf("  - %s\n", item)
    }
    return nil
}

func commandPokedex() error {
    fmt.Println("Your Pokedex:")
    for key, _ := range userPokedex {
        fmt.Printf("  - %s\n", key)
    }
    return nil
}

func fetchData(url string) (map[string]interface{}, error) {
    m := map[string]interface{}{}
    var body []byte

    cachedBytes, ok := cache.Get(url)
    if ok {
    	body = cachedBytes 
    } else {
        res, err := http.Get(url)
        if err != nil {
            return nil, err
        }
        body, err = io.ReadAll(res.Body)
        defer res.Body.Close()

        if res.StatusCode > 299 {
            return nil, fmt.Errorf("Got unexpected StatusCode: %v", res.StatusCode)
        }
        if err != nil {
            return nil, err
        }
	cache.Add(url, body)
    }
    json.Unmarshal(body, &m)
    return m, nil
}

func runCommandMap(url string) error {
    results, err := fetchData(url)
    if err != nil {
        return err
    }
    commands["map"].config.Next = results["next"].(string)
    prev, ok := results["previous"].(string)
    if ok {
	commands["map"].config.Previous = prev
    } else {
	commands["map"].config.Previous = "null"
    }
    for _, item := range results["results"].([]interface{}) {
	itemMap, ok := item.(map[string]interface{})
	if ok {
	    fmt.Println(itemMap["name"])
        }
    }
    return nil
}

func commandMap() error {
    url := commands["map"].config.Next
    return runCommandMap(url) 
}

func commandMapB() error {
    url := commands["mapb"].config.Previous
    if url == "null" {
	fmt.Println("you're on the first page")
	return nil
    }
    return runCommandMap(url) 
}

func main() {
    var mapConfig = commandConfig{
        Next:        "https://pokeapi.co/api/v2/location-area",
        Previous:    "null",
        Area:        "null",
        PokemonName: "null",
    }

    commands["help"] = cliCommand{
        name:        "help",
        description: "Displays a help message",
        callback:    commandHelp, 
    }
    commands["map"] = cliCommand{
	name:        "map",
        description: "Display location areas",
        callback:    commandMap,
	config:      &mapConfig,
    }
    commands["mapb"] = cliCommand{
	name:        "mapb",
        description: "Display previous locations",
        callback:    commandMapB,
        config:      &mapConfig,
    }
    commands["explore"] = cliCommand{
        name:        "explore",
        description: "Discover pokemon",
        callback:     commandExplore,
	config:       &mapConfig, 
    }    
    commands["catch"] = cliCommand{
        name:        "catch",
        description: "Catch a pokemon",
        callback:    commandCatch,
        config:      &mapConfig,
    }
    commands["inspect"] = cliCommand{
        name:        "inspect",
        description: "Inspect a pokemon in the Pokedex",
        callback:    commandInspect,
        config:      &mapConfig,
    }
    commands["pokedex"] = cliCommand{
        name:        "pokedex",
        description: "List pokemon in your Pokedex",
        callback:    commandPokedex,
        config:      &mapConfig,
    }
    scanner := bufio.NewScanner(os.Stdin)
    for {
        fmt.Print("Pokedex >")
        scanner.Scan()
        line := scanner.Text()
        words := repl.CleanInput(line)
        command, ok := commands[words[0]]
        if ok {
            if command.name == "explore" {
                if len(words) < 2 {
                    fmt.Println("Command 'explore' requires an area name")
                    continue
                }
            	command.config.Area = words[1]
            }
            if command.name == "catch" {
                if len(words) < 2 {
                    fmt.Println("Command 'catch' requires a pokemon name")
                    continue
                }
                command.config.PokemonName = words[1]
            }
            if command.name == "inspect" {
                if len(words) < 2 {
                    fmt.Println("Command 'inspect' requires a pokemon name")
                    continue
                }
                command.config.PokemonName = words[1]
            }
            err := command.callback()
            if err != nil {
                fmt.Errorf("Got error: %v", err)
            } 
        } else {
            fmt.Println("Unknown command")
        }
    }     
}
