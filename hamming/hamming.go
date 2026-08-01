package hamming

import (
    "unicode/utf8"
    "errors"
)

func Distance(a, b string) (int, error) {
    cnt := 0
    if utf8.RuneCountInString(a) != utf8.RuneCountInString(b) {
		return cnt, errors.New("Lengths differents")
	}
    
	for index, _ := range a {
        if a[index] != b[index] {
			cnt++
        } 
    }
    return cnt, nil
}