package parser

import "os"
import "fmt"
import "bufio"
import "strings"

const DEBUG = false

type Entry struct {
	Src string
	Dst string
}

type Section struct {
	Parent  string
	Entries []Entry
}

type Config struct {
	Profile map[string]*Section
}

func Load(src_file string) (Config, error) {
	file, err := os.Open(src_file)
	if err != nil {
		return Config{}, err
	}

	scanner := bufio.NewScanner(file)

	result := Config{
		make(map[string]*Section),
	}

	for scanner.Scan() {
		hit_header, err := parse_header(scanner, &result)
		if err != nil {
			return Config{}, err
		}

		for hit_header {
			hit_header, err = parse_header(scanner, &result)
			if err != nil {
				return Config{}, err
			}
		}
	}

	err = scanner.Err()
	if err != nil {
		return Config{}, err
	}

	return result, nil
}

func parse_header(scanner *bufio.Scanner, config *Config) (hit_header bool, err error) {
	// Don't call scan in this
	text := scanner.Text()
	// [   header ] 	BAD
	// [header]			GOOD
	text = strings.TrimSpace(text)

	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		// Handle header
		text, _ = strings.CutPrefix(text, "[")
		text, _ = strings.CutSuffix(text, "]")

		before, after, found := strings.Cut(text, " inherits ")
		if found {
			before = strings.TrimSpace(before)
			after = strings.TrimSpace(after)

			config.Profile[before] = &Section{}
			config.Profile[before].Parent = after

			hit_header := parse_entries(scanner, config.Profile[before])
			return hit_header, nil
		} else {
			text = strings.TrimSpace(text)

			config.Profile[text] = &Section{}
			config.Profile[text].Parent = ""

			hit_header := parse_entries(scanner, config.Profile[text])
			return hit_header, nil
		}
	}

	return false, nil
}

func parse_entries(scanner *bufio.Scanner, section *Section) (hit_header bool) {
	for scanner.Scan() {
		entry, err, stop := parse_entry(scanner)
		if err != nil {
			if DEBUG {
				fmt.Printf("parse_entry error: %s\n", err.Error())
			}
		} else {
			section.Entries = append(section.Entries, entry)
		}

		if stop {
			if DEBUG {
				fmt.Printf("stopping\n")
			}
			return true
		}
	}

	return false
}

func parse_entry(scanner *bufio.Scanner) (entry Entry, err error, stop bool) {
	// Don't call scan in this
	text := scanner.Text()
	text = strings.TrimSpace(text)

	if strings.HasPrefix(text, "[") {
		return Entry{}, fmt.Errorf("Entry is a header"), true
	}

	before, after, found := strings.Cut(text, "->")
	if found {
		before = strings.TrimSpace(before)
		after = strings.TrimSpace(after)

		return Entry{before, after}, nil, false
	} else {
		return Entry{}, fmt.Errorf("Entry line missing \"->\""), false
	}
}

func Save(config Config, dst_file string) error {
	file, err := os.Create(dst_file)
	if err != nil {
		return err
	}
	defer file.Close()

	for name, section := range config.Profile {
		fmt.Fprintf(file, "[%s inherits %s]\n", name, section.Parent)

		for _, entry := range section.Entries {
			fmt.Fprintf(file, "%s -> %s\n", entry.Src, entry.Dst)
		}
	}

	return nil
}
