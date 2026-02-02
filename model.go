package main

// create  the  type   for the table 
type  User struct{
	ID uint `json:"userid" gorm:"primary key"`
	Username string  `json:"username"`
Password string `json:"password,omitempty"`

}