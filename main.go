package main

import "fmt"
import "flag"
import "path/filepath"

import "github.com/rytrix/dotfile-manager2/parser"
import "github.com/rytrix/dotfile-manager2/utils"

func main() {
	dryrun := flag.Bool("dryrun", true, "print actions without doing them")
	help := flag.Bool("help", false, "print the help menu")
	config_file := flag.String("config", "config", "the config file to load")
	profiles := flag.Bool("profiles", false, "print available profiles and exit")
	deploy_section := flag.String("deploy", "", "symlink the provided section")
	clean_section := flag.String("clean", "", "remove symlinks for the provided section")

	flag.Parse()

	if *dryrun {
		fmt.Println("Dryrun")
	}
	if *help {
		flag.Usage()
		return
	}

	var err error
	*config_file, err = filepath.Abs(*config_file)
	if err != nil {
		fmt.Println("Failed to", err.Error())
		return
	}
	utils.ConfigPath = filepath.Dir(*config_file)

	config, err := parser.Load(*config_file)
	if err != nil {
		fmt.Println("Failed to", err.Error())
		return
	}

	if *profiles {
		printProfiles(&config)
		return
	}

	if *deploy_section != "" {
		err := checkChain(&config, *deploy_section)
		if err != nil {
			fmt.Println("Failed to", err.Error())
			return
		}
		// clean old config, if it exists
		old_config, err := parser.Load(*config_file + ".old")

		if err == nil {
			err = clean(&old_config, "old", *dryrun)
			if err != nil {
				fmt.Println("Failed to", err.Error())
				return
			}
		}

		// Deploy new config
		err = deploy(&config, *deploy_section, *dryrun)
		if err != nil {
			fmt.Println("Failed to", err.Error())
			return
		}

		// Save the config file with the old section included as .old
		if !*dryrun {
			err = parser.Save(&config, *config_file+".old")
			if err != nil {
				fmt.Println("Failed to", err.Error())
				return
			}
		}
	}

	if *clean_section != "" {
		err := checkChain(&config, *clean_section)
		if err != nil {
			fmt.Println("Failed to", err.Error())
			return
		}
		err = clean(&config, *clean_section, *dryrun)
		if err != nil {
			fmt.Println("Failed to", err.Error())
			return
		}
	}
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

func deploy(config *parser.Config, in_profile string, dryrun bool) error {
	if section, ok := config.Profiles[in_profile]; ok {
		fmt.Printf("Deploying %s\n", in_profile)
		config.Profiles["old"] = &parser.Section{Parent: ""}
		err := deploySection(config, section, dryrun)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("deploy \"%s\"", in_profile)
	}

	return nil
}

func deploySection(config *parser.Config, section *parser.Section, dryrun bool) error {
	if section.Parent != "" {
		if parent_section, ok := config.Profiles[section.Parent]; ok {
			err := deploySection(config, parent_section, dryrun)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("find section parent \"%s\"", section.Parent)
		}
	}

	for _, entry := range section.Entries {
		err := utils.Symlink(entry.Src, entry.Dst, dryrun)
		if err != nil {
			fmt.Printf("Failed to symlink: %s\n", err.Error())
		} else {
			config.Profiles["old"].Entries = append(config.Profiles["old"].Entries, parser.Entry{Src: entry.Src, Dst: entry.Dst})
		}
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
		if parent_section, ok := config.Profiles[section.Parent]; ok {
			err := cleanSection(config, parent_section, dryrun)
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
