# Calculatrice de notes

## Description
Ce projet est un exercice réalisé en Go. Il permet de calculer la moyenne de plusieurs notes saisies par l'utilisateur dans le terminal.

## Fonctionnalités
- Demander le nombre de notes à saisir.
- Refuser les nombres de notes invalides (texte, décimaux, zéro et nombres négatifs).
- Récupérer les notes une par une.
- Vérifier que chaque note est comprise entre 0 et 20.
- Redemander une saisie lorsqu'elle est invalide.
- Calculer la somme des notes.
- Calculer et afficher la moyenne.

## Technologies utilisées
- Go (Golang)

## Lancer le programme

Dans le terminal, exécuter :

```bash
go run main.go
```

## Objectif du projet

Découvrir les bases du langage Go :
- Variables et types `int` et `float64`
- Boucles `for`
- Conditions `if`
- Gestion des erreurs avec `err`
- Saisie utilisateur avec `bufio.Scanner`
- Conversion de types avec `strconv.Atoi()` et `strconv.ParseFloat()`
- Utilisation de `continue`, `break` et `return`
- Calcul d'une moyenne

