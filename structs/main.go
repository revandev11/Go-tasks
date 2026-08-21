package main
import "fmt"

type contactInfo struct{
	gmail string
	zip int
}

type person struct{
	firstName string
	lastName string
	 contactInfo
}
func main(){
	revan:=person{
		firstName:"Revan",
		lastName: "Abushov",
		contactInfo:contactInfo{gmail:"revan@gmail.com",
	zip:12344,
	},
	}
	revan.update("revis")
	revan.print()
}
func (p person) print(){
	fmt.Printf("%+v",p)
}
func (p *person)update(newFirstaName string){
	p.firstName=newFirstaName
}