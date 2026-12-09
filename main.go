package main

import "fmt"

import "github.com/rytrix/dotfile-manager2/parser"
import "github.com/rytrix/dotfile-manager2/utils"

/*
	 	TODO:
		CLI interface

		Profile List

		Implement deploy
		Implement remove links

		Store config.old
*/

func main() {
	config, err := parser.Load("test")
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = deploy(&config, "debian-server", true)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = undeploy(&config, "old", true)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = parser.Save(config, "test.old")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
}

func undeploy(config *parser.Config, in_profile string, dryrun bool) error {
	if section, ok := config.Profiles[in_profile]; ok {
		err := undeploy_section(config, section, dryrun)
		if err != nil {
			return err
		}
	}

	return nil
}

func undeploy_section(config *parser.Config, section *parser.Section, dryrun bool) error {
	if section.Parent != "" {
		if parent_section, ok := config.Profiles[section.Parent]; ok {
			err := undeploy_section(config, parent_section, dryrun)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("Could not find section parent \"%s\"", section.Parent)
		}
	}

	for _, entry := range section.Entries {
		err := utils.RemoveSymlink(entry.Dst, dryrun)
		if err != nil {
			fmt.Printf("Failed to remove symlink: %s", err.Error())
		}
	}

	return nil
}

func deploy(config *parser.Config, in_profile string, dryrun bool) error {
	if section, ok := config.Profiles[in_profile]; ok {
		config.Profiles["old"] = &parser.Section{Parent: ""}
		err := deploy_section(config, section, dryrun)
		if err != nil {
			return err
		}
	}

	return nil
}

func deploy_section(config *parser.Config, section *parser.Section, dryrun bool) error {
	if section.Parent != "" {
		if parent_section, ok := config.Profiles[section.Parent]; ok {
			err := deploy_section(config, parent_section, dryrun)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("Could not find section parent \"%s\"", section.Parent)
		}
	}

	for _, entry := range section.Entries {
		config.Profiles["old"].Entries = append(config.Profiles["old"].Entries, parser.Entry{Src: entry.Src, Dst: entry.Dst})
		err := utils.Symlink(entry.Src, entry.Dst, dryrun)
		if err != nil {
			fmt.Printf("Failed to symlink: %s", err.Error())
		}
	}

	return nil
}
