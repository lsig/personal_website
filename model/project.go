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
	ButtonText   string
}

var Projects = []ProjectProps{
	{
		Title:        "Skills and Interests",
		Introduction: "I have experience in a wide array of programming languages, frameworks, and technologies, with a keen focus on web development, cybersecurity, operating systems, and networking. I am always striving to improve my skills and learn from others.",
		Item_one:     "Programming Languages: Proficient in JavaScript/TypeScript, Go and Python; intermediate skills in Rust and C++. I've dabbled in Java, but let's just say I am actively trying to purge my memory of that experience.",
		Item_two:     "Web Development: Experience with React, TailwindCSS, HTMX and server-side frameworks like Echo (Go), Actix-Web (Rust), FastAPI (Python), and Express (JS).",
		Item_three:   "DevOps and Data Management: Proficient in Docker, Git, Vim, Postman, Burp Suite, Linux, Bash/Zsh, RESTful APIs, PostgreSQL, MongoDB, and machine learning tools like PyTorch and Scikit-Learn.",
		Conclusion:   "In a nutshell, I'm a tech enthusiast who loves to tinker with codes and scripts, blending creativity with logic. Whether it's securing a network, developing a web app, or diving into the intricacies of operating systems, I'm always up for the challenge. I believe in the power of a good coffee, a strong community, and the never-ending pursuit of learning!",
		Link:         "https://github.com/lsig",
		ButtonText:   "View Profile",
	},
	{
		Title:        "Todo Site - A Full-Stack Web Application",
		Introduction: "The Todo Site project is a comprehensive full-stack web application designed to manage daily tasks efficiently. This project showcases my skills in software development, focusing on both front-end and back-end technologies.",
		Item_one:     "Front-End Development: Utilizes modern web technologies like React (with Typescript) and TailwindCSS to create an intuitive and responsive user interface.",
		Item_two:     "Back-End Integration: Features a robust back-end setup using Rust and ActixWeb, ensuring seamless data handling and server-side logic.",
		Item_three:   "Database Management: Incorporates Postgresql for efficient data storage and retrieval, enabling real-time task updates and management.",
		Conclusion:   "This project exemplifies my ability to create full-stack web applications that are both functional and user-friendly. It's a testament to my understanding of software engineering principles and my commitment to developing practical solutions.",
		Link:         "https://github.com/lsig/todo-site",
		ButtonText:   "View Project",
	},
	{
		Title:        "Beating Flappy Bird With Q-Learning",
		Introduction: "In this project I built two machine learning models for beating flappy bird. The first model utilized Q-Learning and a state dictionary to learn the game. This model was extremely good and got a highscore of 10 million points. This model also won the in-class award: Best performing model, in the class Introduction to Machine Learning. The second model utilized Deep-Q-Learning where instead of a state dictionary it uses a neural network.",
		Item_one:     "Python: Because it has great library support for ML and I am very familiar with the language.",
		Item_two:     "Pytorch: For making and training the Deep-Q-Learning model.",
		Item_three:   "Matplotlib and Pandas: For data visualization and performance metrics.",
		Conclusion:   "This project not only won an award but also significantly deepened my understanding of machine learning techniques. It stands as a testament to the power of combining theoretical knowledge with practical application.",
		Link:         "https://github.com/lsig/QLearningFlappyBird",
		ButtonText:   "View Project",
	},
	{
		Title:        "RC Rover - A Cyber-Physical System",
		Introduction: "In the Cyber-Physical Systems class, I embarked on an ambitious project to create an autonomous RC rover. This project was a perfect blend of hardware interfacing, software engineering, and real-time control systems.",
		Item_one:     "Core Technology: Utilized CircuitPython on a Metro M4 Airlift Express microcontroller, leveraging its robust capabilities for precise control and responsiveness.",
		Item_two:     "Advanced Features: Integrated various Adafruit sensors to enable the rover to follow other RC cars, trace colored lines, and navigate autonomously with built-in collision avoidance.",
		Item_three:   "Remote Control and Automation: Implemented Bluetooth connectivity for remote control operations, while also ensuring the rover could autonomously navigate through predefined paths and obstacles.",
		Conclusion:   "This project was not just about putting together a high-tech RC car; it was an adventurous dive into the realm of cyber-physical systems, where I got to marry my coding skills with real-world physical interactions. It's like building a mini self-driving car, but cooler because it can chase other RC cars!",
		Link:         "http://localhost:3000/static/docs/RC_Rover.pdf",
		ButtonText:   "View Paper",
		//TODO: change linke when site is deployed
	},
	{
		Title:        "Portfolio Website Development - Go, Echo, Templ, and HTMX",
		Introduction: "In a showcase of my web development skills, I took on the exciting project of building my own portfolio website. This venture was not just about creating an online presence but also about deeply engaging with some of the most efficient web technologies.",
		Item_one:     "Language and Framework: Chose Go for its performance and simplicity, coupled with the Echo framework, known for its minimalistic yet powerful features, to build a robust backend.",
		Item_two:     "Frontend Magic: Utilized Templ, a Go templating language, to dynamically generate HTML. This was paired with HTMX to enhance user experience with AJAX capabilities, allowing for a more interactive and responsive interface without the complexity and bloat of JavaScript frameworks.",
		Item_three:   "Deployment: The final product was deployed on AWS, leveraging its reliable and scalable infrastructure to ensure a seamless and professional online presence.",
		Conclusion:   "This project was like conducting an orchestra, where each technology played its unique tune, harmoniously coming together to create a symphony of code. It's a testament to my ability to not just code, but to create an experience, one where Go meets Echo, Templ waltzes with HTMX, all under the grand roof of AWS!",
		Link:         "https://github.com/lsig",
	},
	{
		Title:        "Skills",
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
