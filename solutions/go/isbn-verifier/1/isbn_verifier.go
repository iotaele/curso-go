package isbnverifier

import(
	"strconv"
    "strings"
)


func IsValidISBN(isbn string) bool {
   	isbn = strings.ReplaceAll(isbn, "-", "")
	isbn = strings.ReplaceAll(isbn, " ", "")

	if len(isbn) != 10 {
		return false
	}
	var soma int
	for i := 0; i < 9; i++ {
		digito, err := strconv.Atoi(string(isbn[i]))
		if err != nil {
			return false 
		}
		soma += digito * (10 - i) 
	}

	// Verifica se o último carac é um X 
	ultimo := string(isbn[9])
	var digitoVerificador int 
	if ultimo == "X" || ultimo == "x" {
		digitoVerificador = 10
	} else {
		var err error 
		digitoVerificador, err = strconv.Atoi(ultimo)
		if err != nil {
			return false
		}
	}

	soma += digitoVerificador

	return soma%11 == 0
}
