package main

import "errors"
import "fmt"
import "os"
import "flag"
import "path/filepath"

import "github.com/rytrix/dotfile-manager2/parser"
import "github.com/rytrix/dotfile-manager2/utils"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to", err)
		os.Exit(1)
	}
}

func run() error {
	dryrun := flag.Bool("dryrun", false, "print actions without doing them")
	help := flag.Bool("help", false, "print the help menu")
	configFile := flag.String("config", "config", "the config file to load")
	profiles := flag.Bool("profiles", false, "print available profiles and exit")
	deploySection := flag.String("deploy", "", "symlink the provided section")
	cleanSection := flag.String("clean", "", "remove symlinks for the provided section")

	flag.Parse()

	if *dryrun {
		fmt.Println("Dryrun")
	}
	if *help {
		flag.Usage()
		return nil
	}

	configPath, err := filepath.Abs(*configFile)
	if err != nil {
		return err
	}
	utils.ConfigPath = filepath.Dir(configPath)

	config, err := parser.Load(configPath)
	if err != nil {
		return err
	}

	if *profiles {
		printProfiles(&config)
		return nil
	}

	if *deploySection != "" {
		if err := checkChain(&config, *deploySection); err != nil {
			return err
		}

		if err := cleanOld(configPath, *dryrun); err != nil {
			return err
		}

		// Deploy new config
		deployed, err := deploy(&config, *deploySection, *dryrun)
		if err != nil {
			return err
		}

		// Save what was deployed as the "old" section of .old
		if !*dryrun {
			if err := parser.Save(deployed, configPath+".old"); err != nil {
				return err
			}
		}
	}

	if *cleanSection != "" {
		if err := checkChain(&config, *cleanSection); err != nil {
			return err
		}

		if err := cleanOld(configPath, *dryrun); err != nil {
			return err
		}

		if err := clean(&config, *cleanSection, *dryrun); err != nil {
			return err
		}

		if *dryrun {
			fmt.Printf("Removing \"%s\"\n", configPath+".old")
		} else if err := os.Remove(configPath + ".old"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	return nil
}

// cleanOld removes the links recorded in configPath.old by the last deploy,
// if that file exists.
func cleanOld(configPath string, dryrun bool) error {
	oldConfig, err := parser.Load(configPath + ".old")
	if err != nil {
		return nil
	}
	return clean(&oldConfig, "old", dryrun)
}

func checkChain(config *parser.Config, name string) error {
	seen := map[string]bool{}
	for name != "" {
		if seen[name] {
			return fmt.Errorf("inheritance loop at section \"%s\"", name)
		}
		seen[name] = true
		if name == "old" {
			return fmt.Errorf("section \"old\" is reserved")
		}
		section, ok := config.Profiles[name]
		if !ok {
			return fmt.Errorf("find section \"%s\"", name)
		}
		name = section.Parent
	}
	return nil
}

func printProfiles(config *parser.Config) {
	for name := range config.Profiles {
		fmt.Println(name)
	}
}

// deploy links every entry of in_profile and its parents, and returns a config
// whose "old" section records the links that were made.
func deploy(config *parser.Config, in_profile string, dryrun bool) (*parser.Config, error) {
	section, ok := config.Profiles[in_profile]
	if !ok {
		return nil, fmt.Errorf("deploy \"%s\"", in_profile)
	}
	fmt.Printf("Deploying %s\n", in_profile)

	// dst -> src; a child's entry replaces its parent's for the same dst
	links := map[string]string{}
	if err := deploySections(config, section, links); err != nil {
		return nil, err
	}

	deployed := &parser.Section{}
	for dst, src := range links {
		err := utils.Symlink(src, dst, dryrun)
		if err != nil {
			fmt.Printf("Failed to symlink: %s\n", err.Error())
		} else {
			deployed.Entries = append(deployed.Entries, parser.Entry{Src: src, Dst: dst})
		}
	}

	return &parser.Config{Profiles: map[string]*parser.Section{"old": deployed}}, nil
}

func deploySections(config *parser.Config, section *parser.Section, links map[string]string) error {
	if section.Parent != "" {
		if parentSection, ok := config.Profiles[section.Parent]; ok {
			err := deploySections(config, parentSection, links)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("find section parent \"%s\"", section.Parent)
		}
	}

	for _, entry := range section.Entries {
		links[entry.Dst] = entry.Src
	}

	return nil
}

func clean(config *parser.Config, in_profile string, dryrun bool) error {
	if section, ok := config.Profiles[in_profile]; ok {
		fmt.Printf("Cleaning %s\n", in_profile)
		err := cleanSection(config, section, dryrun)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("clean \"%s\"", in_profile)
	}

	return nil
}

func cleanSection(config *parser.Config, section *parser.Section, dryrun bool) error {
	if section.Parent != "" {
		if parentSection, ok := config.Profiles[section.Parent]; ok {
			err := cleanSection(config, parentSection, dryrun)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("find section parent \"%s\"", section.Parent)
		}
	}

	for _, entry := range section.Entries {
		err := utils.RemoveSymlink(entry.Dst, dryrun)
		if err != nil {
			fmt.Printf("Failed to remove symlink: %s\n", err.Error())
		}
	}

	return nil
}
