package main

import "fmt"

// only for
func main(){

	// while loop 
	// i := 1;
	// for i <= 5{
	// 	fmt.Println(i);
	// 	i= i +1;
	// }


	for i := 0;i<6;i++{

		if i ==4 {
			continue
		}
		fmt.Println(i);
		// break
	}


	// range

	for i:= range 8{
		fmt.Println(i);
	}

}