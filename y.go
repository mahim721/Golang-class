package main

import "fmt"

/*
//func jamin(a *int) {
//if a==nil {
//fmt.Println("The pointer is empty.")
//} else {
//fmt.Println(a)
//}}

func cs(b *hello, newval string){
b.name=newval
}

func Namaskar(name *string) {
*name ="Hello world " + *name
}


func togglebool(a *bool) {
*a=!*a
}

func pbv ( b hello , newval string)  hello{
b.name=newval
return  b
}


func reset_to_zero(a *int) {
*a = 0
}


func swap(a, b *int) {
       temp:= *a
       *a = *b
       *b = temp
}

type hello struct{
name string
age int
}

func cv(n *hello, newval string){
(*n).name= newval
}

func main() {
//x:= 10
//y:= 91
//fmt.Println("x = ",x)
//fmt.Println("y = ",y)
//swap(&x,&y)
//fmt.Println("After swap:")
//fmt.Println("x = ",x)
//fmt.Println("y = ",y)
//z:= 1
//fmt.Println("z = ",z)
//reset_to_zero(&z)
//fmt.Println("z = ",z)
//d:= true
//fmt.Println("Boolean =",d)
//togglebool(&d)
//fmt.Println("Boolean =",d)
//name:="Mahim"
//Namaskar(&name)
//fmt.Println(name)
//var g *int
//jamin(g)
//h:=8
//jamin(&h)
//fmt.Println(g)
//fmt.Println(h)

s1:=hello{
name:"Mahim",
age:20,
}
var s2 hello
s2.name="Mahima"
s2.age=19

fmt.Println(s1.name)
fmt.Println(s1.age)
fmt.Println(s2.name)
fmt.Println(s2.age)
fmt.Println("Value after Change")
cv(&s1,"Safal")
fmt.Println(s1.name)
cs(&s2,"Nirajan")
fmt.Println(s2.name)
gole :=pbv(s2 , "Suhag")
fmt.Println(gole.name)
}



// Rectangle defines the structure for a rectangle
type Rectangle struct {
    Length float64
    Width  float64
}

// Area calculates the area of the rectangle
func (r Rectangle) Area() float64 {
    return r.Length * r.Width
}

func main() {
    rect := Rectangle{Length: 10.5, Width: 5.0}
    fmt.Printf("The area of the rectangle is: %.2f\n", rect.Area())
}

func calculate ( a float64, b float64) float64{
area:= a*b
return a
}


// CalculateArea takes length 'a' and width 'b' as parameters and returns the area.
func CalculateArea(a, b float64) float64 {
	return a * b
}

func main() {
	result := CalculateArea(10.5, 5.0)
	fmt.Printf("The area of the rectangle is: %.2f\n", result)
}
*/
// Fixed: The return type must list both float64 values in parentheses
func calculate(a float64, b float64) (float64, float64) {
	area := a * b
	para := a + b // Note: Perimeter formula is usually 2 * (a + b)
	return area, para
}

func main() {
	// Fixed: Used the := operator to declare and assign new variables x and y
	x, _ := calculate(4, 5)
	fmt.Printf("Area: %.2f, Perimeter/Parameter: %.2f\n", x)
}
