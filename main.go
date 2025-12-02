package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"
	// <-- add this line
)

var SBox = [8][4][16]int{
	{
		{14, 4, 13, 1, 2, 15, 11, 8, 3, 10, 6, 12, 5, 9, 0, 7},
		{0, 15, 7, 4, 14, 2, 13, 1, 10, 6, 12, 11, 9, 5, 3, 8},
		{4, 1, 14, 8, 13, 6, 2, 11, 15, 12, 9, 7, 3, 10, 5, 0},
		{15, 12, 8, 2, 4, 9, 1, 7, 5, 11, 3, 14, 10, 0, 6, 13},
	},
	{
		{15, 1, 8, 14, 6, 11, 3, 4, 9, 7, 2, 13, 12, 0, 5, 10},
		{3, 13, 4, 7, 15, 2, 8, 14, 12, 0, 1, 10, 6, 9, 11, 5},
		{0, 14, 7, 11, 10, 4, 13, 1, 5, 8, 12, 6, 9, 3, 2, 15},
		{13, 8, 10, 1, 3, 15, 4, 2, 11, 6, 7, 12, 0, 5, 14, 9},
	},
	{
		{10, 0, 9, 14, 6, 3, 15, 5, 1, 13, 12, 7, 11, 4, 2, 8},
		{13, 7, 0, 9, 3, 4, 6, 10, 2, 8, 5, 14, 12, 11, 15, 1},
		{13, 6, 4, 9, 8, 15, 3, 0, 11, 1, 2, 12, 5, 10, 14, 7},
		{1, 10, 13, 0, 6, 9, 8, 7, 4, 15, 14, 3, 11, 5, 2, 12},
	},
	{
		{7, 13, 14, 3, 0, 6, 9, 10, 1, 2, 8, 5, 11, 12, 4, 15},
		{13, 8, 11, 5, 6, 15, 0, 3, 4, 7, 2, 12, 1, 10, 14, 9},
		{10, 6, 9, 0, 12, 11, 7, 13, 15, 1, 3, 14, 5, 2, 8, 4},
		{3, 15, 0, 6, 10, 1, 13, 8, 9, 4, 5, 11, 12, 7, 2, 14},
	},
	{
		{2, 12, 4, 1, 7, 10, 11, 6, 8, 5, 3, 15, 13, 0, 14, 9},
		{14, 11, 2, 12, 4, 7, 13, 1, 5, 0, 15, 10, 3, 9, 8, 6},
		{4, 2, 1, 11, 10, 13, 7, 8, 15, 9, 12, 5, 6, 3, 0, 14},
		{11, 8, 12, 7, 1, 14, 2, 13, 6, 15, 0, 9, 10, 4, 5, 3},
	},
	{
		{12, 1, 10, 15, 9, 2, 6, 8, 0, 13, 3, 4, 14, 7, 5, 11},
		{10, 15, 4, 2, 7, 12, 9, 5, 6, 1, 13, 14, 0, 11, 3, 8},
		{9, 14, 15, 5, 2, 8, 12, 3, 7, 0, 4, 10, 1, 13, 11, 6},
		{4, 3, 2, 12, 9, 5, 15, 10, 11, 14, 1, 7, 6, 0, 8, 13},
	},
	{
		{4, 11, 2, 14, 15, 0, 8, 13, 3, 12, 9, 7, 5, 10, 6, 1},
		{13, 0, 11, 7, 4, 9, 1, 10, 14, 3, 5, 12, 2, 15, 8, 6},
		{1, 4, 11, 13, 12, 3, 7, 14, 10, 15, 6, 8, 0, 5, 9, 2},
		{6, 11, 13, 8, 1, 4, 10, 7, 9, 5, 0, 15, 14, 2, 3, 12},
	},
	{
		{13, 2, 8, 4, 6, 15, 11, 1, 10, 9, 3, 14, 5, 0, 12, 7},
		{1, 15, 13, 8, 10, 3, 7, 4, 12, 5, 6, 11, 0, 14, 9, 2},
		{7, 11, 4, 1, 9, 12, 14, 2, 0, 6, 10, 13, 15, 3, 5, 8},
		{2, 1, 14, 7, 4, 10, 8, 13, 15, 12, 9, 0, 3, 5, 6, 11},
	},
}

var IP = []int{
	58, 50, 42, 34, 26, 18, 10, 2,
	60, 52, 44, 36, 28, 20, 12, 4,
	62, 54, 46, 38, 30, 22, 14, 6,
	64, 56, 48, 40, 32, 24, 16, 8,
	57, 49, 41, 33, 25, 17, 9, 1,
	59, 51, 43, 35, 27, 19, 11, 3,
	61, 53, 45, 37, 29, 21, 13, 5,
	63, 55, 47, 39, 31, 23, 15, 7,
}

var ExpansionTable = []int{
	32, 1, 2, 3, 4, 5,
	4, 5, 6, 7, 8, 9,
	8, 9, 10, 11, 12, 13,
	12, 13, 14, 15, 16, 17,
	16, 17, 18, 19, 20, 21,
	20, 21, 22, 23, 24, 25,
	24, 25, 26, 27, 28, 29,
	28, 29, 30, 31, 32, 1,
}

var P = []int{
	16, 7, 20, 21,
	29, 12, 28, 17,
	1, 15, 23, 26,
	5, 18, 31, 10,
	2, 8, 24, 14,
	32, 27, 3, 9,
	19, 13, 30, 6,
	22, 11, 4, 25,
}

var IP_1 = []int{
	40, 8, 48, 16, 56, 24, 64, 32,
	39, 7, 47, 15, 55, 23, 63, 31,
	38, 6, 46, 14, 54, 22, 62, 30,
	37, 5, 45, 13, 53, 21, 61, 29,
	36, 4, 44, 12, 52, 20, 60, 28,
	35, 3, 43, 11, 51, 19, 59, 27,
	34, 2, 42, 10, 50, 18, 58, 26,
	33, 1, 41, 9, 49, 17, 57, 25,
}

func main() {
	fmt.Println("Welcome to Seurce World..!")
	fmt.Println("Enter your Message")
	Message := bufio.NewReader(os.Stdin)
	Plaintext, _ := Message.ReadString('\n')
	Plaintext = strings.TrimSpace(Plaintext)

	Mainkey := bufio.NewReader(os.Stdin)
	fmt.Println("Enter KEY")
	input, _ := Mainkey.ReadString('\n')
	input = strings.TrimSpace(input)
	EnterKey(input)

	start := time.Now()
	MessageCheck(Plaintext)
	elapsed := time.Since(start)
	fmt.Printf("time : %v\n", elapsed)
}

//--------------------check msg 64 bit or add padding------------------------------------------

func MessageCheck(PlainText string) {

	if len(PlainText)%8 != 0 {
		for len(PlainText)%8 != 0 {
			PlainText += "0"
		}

	}

	for i := 0; i < len(PlainText)/8; i++ {
		s := PlainText[i*8 : i*8+8]
		SA := BiteCon(s)
		fmt.Println(SA)
	}

	//fmt.Println(SA)

	/* s := PlainText[1*8 : 1*8+8]
	fmt.Println(s)
	fmt.Println(PlainText)
	fmt.Println(len(PlainText))
	*/
	//fmt.Println(s)
	//fmt.Println(PlainText)
	//fmt.Println(len(PlainText))

	/* if len(PlainText) > 0 && len(PlainText) <= 8 {
		for len(PlainText) < 8 {
			PlainText += "0"
		}
	} else {
		//return "Msg should be less than 64 bits "
	}
	BiteCon(PlainText) */
	//return PlainText
}

//---------------------- convert plain to bit slice -----------------------------------------------

func BiteCon(PlainText string) []int {
	var bits []int
	for _, b := range []byte(PlainText) {
		for i := 7; i >= 0; i-- {
			bit := (b >> i) & 1
			bits = append(bits, int(bit))
		}
	}
	//fmt.Println(bits)
	IP1(bits)

	return nil
}

//------------------------INITIAL PERMUTATION -------------------------------------------------------

func IP1(PlainText []int) {

	IP64 := make([]int, 64)

	for i := 0; i < 64; i++ {
		IP64[i] = PlainText[(IP[i])-1]

	}
	//fmt.Println("_______________________")
	//	fmt.Println(IP64)
	//fmt.Println("_______________________")
	FeistalFunction(IP64)
}

//------------------------------ Feistal Function --------------------------------------------------

func FeistalFunction(PlainText []int) {

	L := make([]int, 32)
	R := make([]int, 32)
	NewR := make([]int, 32)
	var Rs []int
	R_AfterPermutation := make([]int, 32)
	for i := 0; i < 32; i++ {
		L[i] = PlainText[i]
	}
	for i := 0; i < 32; i++ {
		R[i] = PlainText[len(L)+i]
	}

	for r := 0; r <= 15; r++ {
		Rs = nil
		//fmt.Println(PlainText)
		//fmt.Println(L)
		//fmt.Println(R)

		R_Exp := make([]int, 48)
		for i := 0; i < 48; i++ {
			R_Exp[i] = R[(ExpansionTable[i])-1]
		}
		//fmt.Println("-------------------------CHECK---------------------------------")
		//	fmt.Println(R_Exp)
		//	fmt.Println(RoundKey16[1])
		for j := 0; j < 48; j++ {
			R_Exp[j] = R_Exp[j] ^ RoundKey16[r][j]
		}
		//fmt.Println(R_Exp)

		//	fmt.Println(len(R_Exp))
		for i := 0; i < 8; i++ {
			row := 2*(R_Exp[i*6]) + R_Exp[(i*6)+5]*1
			col := R_Exp[(i*6)+1]*8 + R_Exp[(i*6)+2]*4 + R_Exp[(i*6)+3]*2 + R_Exp[(i*6)+4]*1

			s := SBox[i][row][col]

			for i := 3; i >= 0; i-- {
				Rs = append(Rs, (s>>i)&1)
			}

		}
		//fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++")
		//fmt.Println(Rs)
		//fmt.Println(len(Rs)) //32

		for i := 0; i < 32; i++ {
			R_AfterPermutation[i] = Rs[P[i]-1]

		}
		//fmt.Println(R_AfterPermutation)ua

		for i := 0; i < 32; i++ {
			NewR[i] = L[i] ^ R_AfterPermutation[i]
		}

		copy(L, R)
		copy(R, NewR)
		/* 	L = R
		R = NewR */
	}
	var LR = make([]int, 64)
	for i := 0; i < 32; i++ {
		LR[i] = R[i]
		LR[i+32] = L[i]
	}

	FinalIP(LR)
}

func FinalIP(LR []int) {

	FP := make([]int, 64)
	for i := 0; i < 64; i++ {
		FP[i] = LR[IP_1[i]-1]
	}

	finalBytes := bitsToByte(FP)
	fmt.Printf("Cipher text of the message: %s\n", hex.EncodeToString(finalBytes))
	//fmt.Println("Final Ciphertext (bytes):", finalBytes)
	//fmt.Printf("Final Ciphertext (hex): %s\n", hex.EncodeToString())
	DESCRYPTION(FP)

}

func bitsToByte(bits []int) []byte {
	result := make([]byte, len(bits)/8)

	for i := 0; i < len(bits); i += 8 {
		var b byte = 0
		for j := 0; j < 8; j++ {
			b = (b << 1) | byte(bits[i+j])
		}
		result[i/8] = b
	}
	return result
}

func DESCRYPTION(cipher []int) {
	IP64 := make([]int, 64)

	for i := 0; i < 64; i++ {
		IP64[i] = cipher[(IP[i])-1]

	}
	FeistalFunction1(IP64)
}

func FeistalFunction1(PlainText []int) {

	L := make([]int, 32)
	R := make([]int, 32)
	NewR := make([]int, 32)
	var Rs []int
	R_AfterPermutation := make([]int, 32)
	for i := 0; i < 32; i++ {
		L[i] = PlainText[i]
	}
	for i := 0; i < 32; i++ {
		R[i] = PlainText[len(L)+i]
	}

	//fmt.Println(PlainText)
	//fmt.Println(L)
	//fmt.Println(R)
	for r := 15; r >= 0; r-- {
		Rs = nil
		R_Exp := make([]int, 48)
		for i := 0; i < 48; i++ {
			R_Exp[i] = R[(ExpansionTable[i])-1]
		}
		//fmt.Println("-------------------------CHECK---------------------------------")
		//	fmt.Println(R_Exp)
		//	fmt.Println(RoundKey16[1])
		for i := 0; i < 48; i++ {
			R_Exp[i] = R_Exp[i] ^ RoundKey16[r][i]
		}
		//fmt.Println(R_Exp)

		//fmt.Println(len(R_Exp))
		for i := 0; i < 8; i++ {
			row := 2*(R_Exp[i*6]) + R_Exp[(i*6)+5]*1
			col := R_Exp[(i*6)+1]*8 + R_Exp[(i*6)+2]*4 + R_Exp[(i*6)+3]*2 + R_Exp[(i*6)+4]*1

			s := SBox[i][row][col]

			for i := 3; i >= 0; i-- {
				Rs = append(Rs, (s>>i)&1)
			}

		}
		//fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++")
		//fmt.Println(Rs)
		//fmt.Println(len(Rs)) //32

		for i := 0; i < 32; i++ {
			R_AfterPermutation[i] = Rs[P[i]-1]

		}
		//fmt.Println(R_AfterPermutation)

		for i := 0; i < 32; i++ {
			NewR[i] = L[i] ^ R_AfterPermutation[i]

		}
		//fmt.Println(NewR)

		copy(L, R)
		copy(R, NewR)
	}
	var LR = make([]int, 64)
	for i := 0; i < 32; i++ {
		LR[i] = R[i]
		LR[i+32] = L[i]
	}

	FinalIP2(LR)
}

func FinalIP2(LR []int) {

	FP := make([]int, 64)
	for i := 0; i < 64; i++ {
		FP[i] = LR[IP_1[i]-1]
	}
	//	fmt.Println(FP)

	finalBytes1 := bitsToByte(FP)
	s := string(finalBytes1)
	//	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++")
	//fmt.Println("Original plaintext :", s)
	newString := strings.ReplaceAll(s, "0", "")
	fmt.Println("Original Plaintext :", newString)
}

/* unc DESFunction(PlainText string) string {
	MessageCheck(PlainText)
	//fmt.Println(MessageCheck(PlainText))
	return ""
} */

/* for i := 3; i >= 0; i-- {
d := s % 2
Rs = append(Rs, d)
s = s / 2

/* fmt.Println(b) */
