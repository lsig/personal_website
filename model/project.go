package model

import "github.com/a-h/templ"

type ProjectProps struct {
	Title        string
	Introduction string
	Item_one     string
	Item_two     string
	Item_three   string
	Conclusion   string
	Link         templ.SafeURL
}

var Projects = []ProjectProps{
	{
		Title:        "Beating Flappy Bird With Q-Learning",
		Introduction: "In this project I built two machine learning models for beating flappy bird. The first model utilized Q-Learning and a state dictionary to learn the game. This model was extremely good and got a highscore of 10 million points. This model also won the in-class award: Best performing model, in the class Introduction to Machine Learning. The second model utilized Deep-Q-Learning where instead of a state dictionary it uses a neural network.",
		Item_one:     "Python: Because it has great library support for ML and I am very familiar with the language.",
		Item_two:     "Pytorch: For making and training the Deep-Q-Learning model.",
		Item_three:   "Matplotlib and Pandas: For data visualization and performance metrics.",
		Conclusion:   "This project not only won an award but also significantly deepened my understanding of machine learning techniques. It stands as a testament to the power of combining theoretical knowledge with practical application.",
		Link:         "https://github.com/lsig/QLearningFlappyBird",
	},
	{
		Title:        "Project 1",
		Introduction: "Introduction of Project 1",
		Item_one:     "Something",
		Item_two:     "Something",
		Item_three:   "Something",
		Conclusion:   "Very good",
		Link:         "https://github.com/lsig",
	},
	{
		Title:        "Project 1",
		Introduction: "Introduction of Project 1",
		Item_one:     "Something",
		Item_two:     "Something",
		Item_three:   "Something",
		Conclusion:   "Very good",
		Link:         "https://github.com/lsig",
	},
	{
		Title:        "Project 1",
		Introduction: "Introduction of Project 1",
		Item_one:     "Something",
		Item_two:     "Something",
		Item_three:   "Something",
		Conclusion:   "Very good",
		Link:         "https://github.com/lsig",
	},
	{
		Title:        "Project 1",
		Introduction: "Introduction of Project 1",
		Item_one:     "Something",
		Item_two:     "Something",
		Item_three:   "Something",
		Conclusion:   "Very good",
		Link:         "https://github.com/lsig",
	},
	{
		Title:        "Project 1",
		Introduction: "Introduction of Project 1",
		Item_one:     "Something",
		Item_two:     "Something",
		Item_three:   "Something",
		Conclusion:   "Very good",
		Link:         "https://github.com/lsig",
	},
}
