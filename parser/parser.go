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
	Profiles map[string]*Section
}

func Load(src_file string) (Config, error) {
	file, err := os.Open(src_file)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	result := Config{
		make(map[string]*Section),
	}

	for scanner.Scan() {
		hit_header, err := parseHeader(scanner, &result)
		if err != nil {
			return Config{}, err
		}

		for hit_header {
			hit_header, err = parseHeader(scanner, &result)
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

func parseHeader(scanner *bufio.Scanner, config *Config) (hit_header bool, err error) {
	// Don't call scan in this
	text := scanner.Text()
	// [   header ] 	BAD
	// [header]			GOOD
	text = strings.TrimSpace(text)

	text, _, _ = strings.Cut(text, "#")
	text = strings.TrimSpace(text)

	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		// Handle header
		text, _ = strings.CutPrefix(text, "[")
		text, _ = strings.CutSuffix(text, "]")

		before, after, found := strings.Cut(text, " inherits ")
		if found {
			before = strings.TrimSpace(before)
			after = strings.TrimSpace(after)

			config.Profiles[before] = &Section{}
			config.Profiles[before].Parent = after

			hit_header := parseEntries(scanner, config.Profiles[before])
			return hit_header, nil
		} else {
			text = strings.TrimSpace(text)

			config.Profiles[text] = &Section{}
			config.Profiles[text].Parent = ""

			hit_header := parseEntries(scanner, config.Profiles[text])
			return hit_header, nil
		}
	}

	return false, nil
}

func parseEntries(scanner *bufio.Scanner, section *Section) (hit_header bool) {
	for scanner.Scan() {
		entry, err, stop := parseEntry(scanner)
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

func parseEntry(scanner *bufio.Scanner) (entry Entry, err error, stop bool) {
	// Don't call scan in this
	text := scanner.Text()
	text = strings.TrimSpace(text)

	if strings.HasPrefix(text, "[") {
		return Entry{}, fmt.Errorf("entry is a header"), true
	}

	if strings.HasPrefix(text, "#") {
		return Entry{}, fmt.Errorf("comment"), false
	}

	text, _, _ = strings.Cut(text, "#")
	text = strings.TrimSpace(text)

	before, after, found := strings.Cut(text, "->")
	if found {
		before = strings.TrimSpace(before)
		after = strings.TrimSpace(after)

		if before == "" || after == "" {
			return Entry{}, fmt.Errorf("entry has an empty side"), false
		}

		return Entry{before, after}, nil, false
	} else {
		return Entry{}, fmt.Errorf("entry line missing \"->\""), false
	}
}

func Save(config *Config, dst_file string) error {
	file, err := os.Create(dst_file)
	if err != nil {
		return err
	}
	defer file.Close()

	for name, section := range config.Profiles {
		if section.Parent != "" {
			_, err = fmt.Fprintf(file, "[%s inherits %s]\n", name, section.Parent)
			if err != nil {
				return err
			}
		} else {
			_, err = fmt.Fprintf(file, "[%s]\n", name)
			if err != nil {
				return err
			}
		}

		for _, entry := range section.Entries {
			_, err = fmt.Fprintf(file, "%s -> %s\n", entry.Src, entry.Dst)
			if err != nil {
				return err
			}
		}
	}

	return file.Close()
}
