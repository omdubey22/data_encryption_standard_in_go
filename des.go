package main

var RoundKey16 [][]int

func EnterKey(input string) {

	if len(input) > 0 && len(input) <= 8 {
		for len(input) < 8 {
			input += "0"
		}

	} else {
		panic("Keysize should be less the 64 bits")

	}
	BiteConversion(input)
	// return input
}

func BiteConversion(input string) /* []int */ {
	var bits []int
	for _, b := range []byte(input) {
		for i := 7; i >= 0; i-- {
			bit := (b >> i) & 1
			bits = append(bits, int(bit))
		}
	}
	PC1(bits)
	//return bits
}

func PC1(input []int) {
	//fmt.Println("---", input)
	var Pcbit []int
	for i := 0; i < len(input); i++ {

		if i%8 != 7 {
			Pcbit = append(Pcbit, input[i])
		}
	}
	//	fmt.Println(Pcbit)
	//	fmt.Println(len(Pcbit))
	DivideandShift(Pcbit)
}

func DivideandShift(input []int) {

	var left []int
	var right []int

	for i := 0; i < 28; i++ {
		left = append(left, input[i])
	}

	for i := 28; i < len(input); i++ {
		right = append(right, input[i])
	}
	/*
		fmt.Println(len(left))
		fmt.Println(left)
		fmt.Println(len(right))
		fmt.Println(right) */
	RoundKey(left, right)

}

func RoundKey(left []int, right []int) {
	//	var rkeys [][]int
	pc2 := []int{
		14, 17, 11, 24, 1, 5,
		3, 28, 15, 6, 21, 10,
		23, 19, 12, 4, 26, 8,
		16, 7, 27, 20, 13, 2,
		41, 52, 31, 37, 47, 55,
		30, 40, 51, 45, 33, 48,
		44, 49, 39, 56, 34, 53,
		46, 42, 50, 36, 29, 32,
	}
	var bit56 []int
	pc48 := make([]int, 48)
	//fmt.Println(left)
	// fmt.Println("--------------------------------------------------------------------------------------------------------------------------------------------------")
	for i := 1; i <= 16; i++ {
		if i == 1 || i == 2 || i == 9 || i == 16 {
			left = append(left[1:], left[:1]...)
			right = append(right[1:], right[:1]...)
			//fmt.Println(left)
			//fmt.Println(right)
		} else {
			left = append(left[2:], left[:2]...)
			right = append(right[2:], right[:2]...)
			//fmt.Println(left)
			//fmt.Println(right)
		}

		bit56 = append(left, right...)
		for i := 0; i < 48; i++ {
			pc48[i] = bit56[(pc2[i])-1]

		}

		RoundKey16 = append(RoundKey16, pc48)
		//	fmt.Println(RoundKey16)

		//rkeys = append(rkeys, append([]int{}, pc48...))
	}

	//fmt.Println(RoundKey16)

}

//	fmt.Println(rkeys)

/*  else {
firstleft := left[0]
secondleft := left[1]
firstright := right[0]
secondright := right[1]
for i := 0,j:=2; i < len(left)-2; i++,j++{
	left[i] = left[j]
	right[i] = right[j]
}
left[len(left)-2] = firstleft
left[len(left)-1] = secondleft
right[len(right)-2] = firstright
right[len(right)-1] = secondright
fmt.Println(left) */
//fmt.Println(right)

//	first := left[0]
//	for i := 0; i < len(left)-1; i++ {
//		left[i] = left[i+1]
//		right[i] = right[i+1]
//}
//left[len(left)-1] = first
//right[len(right)-1] = first
//fmt.Println(left)
//fmt.Println(right)
//}
//}

/*
	 	for i, rk := range rkeys {
			fmt.Printf("Round %2d key (len=%d): %v\n", i+1, len(rk), rk)
		}
*/
