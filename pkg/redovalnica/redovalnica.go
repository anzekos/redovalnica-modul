package redovalnica

import "fmt"

type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

type Redovalnica struct {
	Studenti map[string]Student
	StOcen   int
	MinOcena int
	MaxOcena int
}

func New() *Redovalnica {
	return &Redovalnica{
		Studenti: make(map[string]Student),
		StOcen:   3,
		MinOcena: 0,
		MaxOcena: 10,
	}
}

func (r *Redovalnica) DodajOceno(vpisnaStevilka string, ocena int) error {
	if ocena < r.MinOcena || ocena > r.MaxOcena {
		return fmt.Errorf("ocena mora biti med %d in %d", r.MinOcena, r.MaxOcena)
	}

	student, exists := r.Studenti[vpisnaStevilka]
	if !exists {
		return fmt.Errorf("študent z vpisno številko %s ni na seznamu", vpisnaStevilka)
	}

	student.Ocene = append(student.Ocene, ocena)
	r.Studenti[vpisnaStevilka] = student
	return nil
}

func (r *Redovalnica) IzpisVsehOcen() {
	fmt.Println("REDOVALNICA:")
	for vpisna, student := range r.Studenti {
		fmt.Printf("%s - %s %s: %v\n", vpisna, student.Ime, student.Priimek, student.Ocene)
	}
}

func (r *Redovalnica) IzpisiKoncniUspeh() {
	for _, student := range r.Studenti {
		povprecnaOcena := povprecje(student.Ocene)
		komentar := r.komentarZaUspeh(povprecnaOcena, len(student.Ocene))

		fmt.Printf("%s %s: povprečna ocena %.1f -> %s\n",
			student.Ime, student.Priimek, povprecnaOcena, komentar)
	}
}

func povprecje(ocene []int) float64 {
	if len(ocene) == 0 {
		return 0.0
	}

	sum := 0
	for _, ocena := range ocene {
		sum += ocena
	}
	return float64(sum) / float64(len(ocene))
}

func (r *Redovalnica) komentarZaUspeh(povprecnaOcena float64, stOcen int) string {
	if stOcen < r.StOcen {
		return "Premalo ocen za končno oceno"
	}

	switch {
	case povprecnaOcena >= 9:
		return "Odličen študent!"
	case povprecnaOcena >= 6:
		return "Povprečen študent"
	default:
		return "Neuspešen študent"
	}
}
