package main
import "fmt"

func main(){
numbs:=[]int{1,2,3,4,5,6,7,8,9,10}
	for _,numb:=range(numbs){
		if numb%2!=0{
			fmt.Println(numb,"is odd ")
		}else {
			fmt.Println(numb,"it is even ") 
		}
	}
}