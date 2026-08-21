package main


 func main(){
	// var kisiler map[string]string
	// kisiler:=make(map[string]string)
		kisiler:=map[string]string{
			"ad":"Revan",
			"soyad":"Abusov",
			"yas":"20",
			"cins":"kisi",
		}
printMap(kisiler)		
}
func printMap(k map[string]string){
	 for p,i:=range k{
		println("adam",p,":",i)
	 }
}