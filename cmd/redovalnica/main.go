package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/anzekos/redovalnica-modul/pkg/redovalnica"
	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name:  "redovalnica",
		Usage: "Aplikacija za upravljanje študentskih ocen",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:    "stOcen",
				Aliases: []string{"s"},
				Value:   3,
				Usage:   "Najmanjše število ocen potrebnih za pozitivno oceno",
			},
			&cli.IntFlag{
				Name:    "minOcena",
				Aliases: []string{"min"},
				Value:   0,
				Usage:   "Najmanjša možna ocena",
			},
			&cli.IntFlag{
				Name:    "maxOcena",
				Aliases: []string{"max"},
				Value:   10,
				Usage:   "Največja možna ocena",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			r := redovalnica.New()
			r.StOcen = cmd.Int("stOcen")
			r.MinOcena = cmd.Int("minOcena")
			r.MaxOcena = cmd.Int("maxOcena")

			r.Studenti = map[string]redovalnica.Student{
				"63210001": {
					Ime:     "Ana",
					Priimek: "Novak",
					Ocene:   []int{10, 9, 8},
				},
				"63210002": {
					Ime:     "Boris",
					Priimek: "Kralj",
					Ocene:   []int{6, 7, 5, 8},
				},
				"63210003": {
					Ime:     "Janez",
					Priimek: "Novak",
					Ocene:   []int{4, 5, 3, 5},
				},
			}

			fmt.Printf("Nastavitve: stOcen=%d, minOcena=%d, maxOcena=%d\n\n",
				r.StOcen, r.MinOcena, r.MaxOcena)

			fmt.Println("Dodajanje ocen:")
			if err := r.DodajOceno("63210001", 10); err != nil {
				fmt.Printf("Napaka: %v\n", err)
			} else {
				fmt.Println("Ocena uspešno dodana")
			}

			if err := r.DodajOceno("63210001", 15); err != nil {
				fmt.Printf("Napaka: %v\n", err)
			}

			if err := r.DodajOceno("63210099", 5); err != nil {
				fmt.Printf("Napaka: %v\n", err)
			}
			fmt.Println()

			r.IzpisVsehOcen()
			fmt.Println()
			r.IzpisiKoncniUspeh()

			return nil
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
