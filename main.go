/*
Kullanıcıdan bir tam sayı listesi (boşlukla ayrılmış) al.
Bu sayıların toplamını ve ortalamasını ekrana yaz.

Input:
10 20 30 40
Output:
Toplam: 100
Ortalama: 25
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var toplam, ortalama, z int
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	value := strings.Fields(text)
	for _, v := range value {
		z, _ = strconv.Atoi(v)
		toplam = toplam + z
	}
	ortalama = toplam / len(value)
	fmt.Print(ortalama)
	fmt.Print(toplam)
}
