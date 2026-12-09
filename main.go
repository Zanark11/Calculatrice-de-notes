package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var nombreNotes int

	lecteur := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Combien de notes souhaites-tu saisir ?")
		if !lecteur.Scan() {
			fmt.Println("Erreur : impossible de lire la saisie.")
			return
		}

		saisie := lecteur.Text()

		nombre, err := strconv.Atoi(saisie)

		if err != nil {
			fmt.Println("Erreur : veuillez saisir un nombre entier valide.")
			continue
		}

		if nombre <= 0 {
			fmt.Println("Erreur : le nombre de notes doit être supérieur à zéro.")
			continue
		}

		nombreNotes = nombre
		break
	}

	var somme float64 = 0

	for i := 0; i < nombreNotes; i++ {

		for {
			fmt.Println("Entre une note :")

			if !lecteur.Scan() {
				fmt.Println("Erreur : impossible de lire la saisie.")
				return
			}

			saisie := lecteur.Text()

			note, err := strconv.ParseFloat(saisie, 64)

			if err != nil {
				fmt.Println("Erreur : veuillez saisir un nombre valide.")
				continue
			}

			if note < 0 || note > 20 {
				fmt.Println("Erreur : la note doit être comprise entre 0 et 20.")
				continue
			}

			somme = somme + note
			break
		}
	}
	moyenne := somme / float64(nombreNotes)
	fmt.Println("La moyenne est :", moyenne)
}
