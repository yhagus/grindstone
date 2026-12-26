// Command setup prepares the .env of an installation. It creates the file from
// .env.example when there is none, generates the missing secrets, keeps
// everything else and checks the result. APP_ENV=production applies the rules
// of a deployment. Run it again at any time.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strings"

	"grindstone/internal/conf"
)

const (
	envFile     = ".env"
	exampleFile = ".env.example"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal("setup: ", err)
	}
}

func run() error {
	mode, ok := os.LookupEnv("APP_ENV")
	if !ok {
		mode = "development"
	}
	if mode != "development" && mode != "production" {
		return errors.New("APP_ENV must be development or production")
	}
	content, err := os.ReadFile(envFile)
	created := errors.Is(err, fs.ErrNotExist)
	if created {
		content, err = os.ReadFile(exampleFile)
	}
	if err != nil {
		return err
	}
	filled, keys, err := fill(content)
	if err != nil {
		return err
	}
	if created || !bytes.Equal(filled, content) {
		if err := save(envFile, filled); err != nil {
			return err
		}
	} else if err := os.Chmod(envFile, 0o600); err != nil {
		return err
	}
	if created {
		fmt.Println("Created .env from .env.example.")
	}
	if len(keys) > 0 {
		fmt.Printf("Generated %s in .env.\n", strings.Join(keys, ", "))
	} else {
		fmt.Println("Kept every secret in .env.")
	}
	values, err := parse(filled)
	if err != nil {
		return err
	}
	if err := conf.ValidateInstallation(mode, values); err != nil {
		return fmt.Errorf("correct .env and run make setup again: %w", err)
	}
	fmt.Printf("The settings in .env are valid for %s.\n", mode)
	return nil
}
