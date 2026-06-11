package main

import "fmt"

//! hashed question
/*
func HashCode(dec string) string {
	result := ""
	size := len(dec)

	for i := 0; i < len(dec); i++ {
		char := dec[i]
		hashed := (int(char) + size) % 127

		if hashed < 32 || hashed > 127 {
			hashed += 33
		}
		result += string(hashed)
	}
	return result
}*/
/*
func HashCode(dec string) string {
	result := ""
	size := len(dec)

	for i := 0; i < len(dec); i++ {
		char := dec[i]
		hashed := (int(char) + size) % 127

		if hashed < 32 && hashed > 127 {
			hashed += 33
		}
		result += string(hashed)
	}
	return result

}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
} */

//! last word
/*
func LasttWord(s string) string {
	result := ""
	flag := false

	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != ' ' {
			result = string(s[i]) + result
			flag = true
		} else if s[i] == ' ' && flag == true {
			break
		}
	}
	return result
}

func main() {
	fmt.Println(LasttWord("   mina     emad    "))
}*/

/*
func FirstWord(s string) string {
	ressult := ""
	flag := false

	for _, m := range s {
		if m != ' ' {
			ressult += string(m)
			flag = true
		} else if m == ' ' && flag == true {
			break
		}
	}
	return ressult
}

func main() {
	fmt.Println(FirstWord("   mina     emad    "))
}*/

/*
func DigiLen(n, base int) int {
	counter := 0
	if !(base >= 2 && base <= 36) {
		return -1
	}

	if n < 0 {
		n = -n
	}

	for n > 0 {
		n = n / base
		counter++
	}
	return counter
}


func main() {
	fmt.Println(DigiLen(100, 10))
	fmt.Println(DigiLen(100, 2))
	fmt.Println(DigiLen(-100, 16))
	fmt.Println(DigiLen(100, -1))
}*/

//! repeating alphabet
/*
func RepeatAlpha(s string) string {
	result := ""

	for _, r := range s {
		if r >= 'a' || r <= 'z' {
			count := int(r-'a') + 1
			for i := 0; i < count; i++ {
				result += string(r)
			}
		} else if r >= 'A' || r <= 'Z' {
			count := int(r-'A') + 1
			for i := 0; i < count; i++ {
				result += string(r)
			}
		} else {
			result += string(r)
		}

	}
	return result

}

func main() {
	fmt.Println(RepeatAlpha("abc"))
	fmt.Println(RepeatAlpha("choumi."))
	fmt.Println(RepeatAlpha(""))
	fmt.Println(RepeatAlpha("abacadaba 01!"))
}*/
/*
func FindPrevPrime(nb int) int {
	if nb < 2 {
		return 0
	}
	for nb >= 2 {
		if isprime(nb) {
			return nb
		}
		nb -= 1
	}
	return 0
}

func isprime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}*/

func isprime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(FindPrevPrime(10))
	fmt.Println(FindPrevPrime(42))
}
