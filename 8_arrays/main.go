package main

import "fmt"

func main(){
	var num [4]int;
	num[0] = 44;

	fmt.Println(num[0])
	fmt.Println(num)
	fmt.Println(len(num))

	nums :=[3]int{1,2,3};
	fmt.Println(nums)

}