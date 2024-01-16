package model

type ProjectProps struct {
	Title        string
	Introduction string
	Item_one     string
	Item_two     string
	Item_three   string
	Conclusion   string
	Link         string
	Video        string
	ButtonText   string
	Tech         string
	TotalTime    string
	Size         string
	Enjoyment    string
}

var Projects = []ProjectProps{
	{
		Title:        "Todo Site - A Full-Stack Web Application",
		Introduction: "The Todo Site project is a comprehensive full-stack web application designed to manage daily tasks efficiently. This project showcases my skills in software development, focusing on both front-end and back-end technologies.",
		Item_one:     "Front-End Development: Utilizes modern web technologies like React (with Typescript) and TailwindCSS to create an intuitive and responsive user interface.",
		Item_two:     "Back-End Integration: Features a robust back-end setup using Rust and ActixWeb, ensuring seamless data handling and server-side logic.",
		Item_three:   "Database Management: Incorporates Postgresql for efficient data storage and retrieval, enabling real-time task updates and management.",
		Tech:         "React & Rust",
		TotalTime:    "30+",
		Size:         "1 developer",
		Enjoyment:    "9.2",
		Conclusion:   "This project exemplifies my ability to create full-stack web applications that are both functional and user-friendly. It's a testament to my understanding of software engineering principles and my commitment to developing practical solutions. Wow thanks ChatGPT!",
		Link:         "https://github.com/lsig/todo-site",
		Video:        "https://www.loom.com/embed/69384336b68b4a96b9a48de442ace570?sid=e032ef34-8556-41ee-a631-ca5c765702bb",
		ButtonText:   "View Project",
	},
	{
		Title:        "Beating Flappy Bird With Q-Learning",
		Introduction: "In this project, I built two machine-learning models for beating Flappy Bird. The first model utilized Q-Learning and a state dictionary to learn the game. This model was extremely good and got a high score of 10 million points. This model also won the in-class award: Best Performing model, in the class Introduction to Machine Learning. The second model utilized Deep-Q-Learning where instead of a state dictionary it uses a neural network.",
		Item_one:     "Python: Because it has great library support for ML and I am very familiar with the language.",
		Item_two:     "Pytorch: For making and training the Deep-Q-Learning model.",
		Item_three:   "Matplotlib and Pandas: For data visualization and performance metrics.",
		Tech:         "Python & Pytorch",
		TotalTime:    "40+",
		Size:         "1 developer",
		Enjoyment:    "8.2",
		Conclusion:   "This project not only won an award but also significantly deepened my understanding of machine-learning techniques. It stands as a testament to the power of combining theoretical knowledge with practical application.",
		Link:         "https://github.com/lsig/QLearningFlappyBird",
		Video:        "https://www.loom.com/embed/345d3c5034bd420ea02443f4031dd3d1?sid=77a4e9be-6373-4961-8f03-81bc228b289c",
		ButtonText:   "View Project",
	},
	{
		Title:        "RC Rover - A Cyber-Physical System",
		Introduction: "In the Cyber-Physical Systems class, I embarked on an ambitious project to create an autonomous RC rover. This project was a perfect blend of hardware interfacing, software engineering, and real-time control systems.",
		Item_one:     "Core Technology: Utilized CircuitPython on a Metro M4 Airlift Express microcontroller, leveraging its robust capabilities for precise control and responsiveness.",
		Item_two:     "Advanced Features: Integrated various Adafruit sensors to enable the rover to follow other RC cars, trace colored lines, and navigate autonomously with built-in collision avoidance.",
		Item_three:   "Remote Control and Automation: Implemented Bluetooth connectivity for remote control operations, while also ensuring the rover could autonomously navigate through predefined paths and obstacles.",
		Tech:         "CircuitPython",
		TotalTime:    "100+",
		Size:         "2 developer",
		Enjoyment:    "7.6",
		Conclusion:   "This project was not just about putting together a DIY RC car; it was an adventurous dive into the realm of cyber-physical systems, where I got to marry my coding skills with real-world physical interactions. It's like building a mini self-driving car, but cooler because it can chase other RC cars!",
		Link:         "http://localhost:3000/static/docs/RC_Rover.pdf",
		Video:        "https://www.youtube.com/embed/i-QHTHni5S0",
		ButtonText:   "View Paper",
		//TODO: change link when site is deployed
	},
	{
		Title:        "Portfolio Website Development - Go, Echo, Templ, and HTMX",
		Introduction: "In a showcase of my web development skills, I took on the exciting project of building my own portfolio website. This venture was not just about creating an online presence but also about deeply engaging with some of the most efficient web technologies.",
		Item_one:     "Language and Framework: Chose Go for its performance and simplicity, coupled with the Echo framework, known for its minimalistic yet powerful features, to build a robust backend.",
		Item_two:     "Frontend Magic: Utilized Templ, a Go templating language, to dynamically generate HTML. This was paired with HTMX to enhance user experience with AJAX capabilities, allowing for a more interactive and responsive interface without the complexity and bloat of JavaScript frameworks. Additionally utilized the TailwindCSS framework and the Flowbite UI library.",
		Item_three:   "Deployment: The final product was deployed on AWS, leveraging its reliable and scalable infrastructure to ensure a seamless and professional online presence.",
		Tech:         "Go & HTMX",
		TotalTime:    "100+",
		Size:         "1 developer",
		Enjoyment:    "9.1",
		Conclusion:   "This project was like conducting an orchestra, where each technology played its unique tune, harmoniously coming together to create a symphony of code. It's a testament to my ability to not just code, but to create an experience, one where Go meets Echo, and Templ waltzes with HTMX, all under the grand roof of AWS!",
		Link:         "https://github.com/lsig",
		Video:        "https://www.loom.com/embed/634313bac5ed42b481e15a5251354376?sid=5b99e488-fdb2-4f38-ab27-4089037453c1",
		ButtonText:   "View Project",
	},
	{
		Title:        "Microservice Architecture",
		Introduction: "This project involves constructing an order system using an event-driven microservice architecture. It demonstrates the principles of scalable, decoupled, and fault-tolerant software design.",
		Item_one:     "Microservice Design: Develops multiple isolated microservices, each handling specific tasks like order creation, charging, and email notifications.",
		Item_two:     "Event-Driven Architecture: Utilizes RabbitMQ for managing events, ensuring efficient communication and workflow management among services.",
		Item_three:   "Technology Stack: Incorporates a diverse set of technologies including REST, Python, Docker, and various databases.",
		Tech:         "FastAPI, RabbitMQ, Docker",
		TotalTime:    "60+",
		Size:         "2 developers",
		Enjoyment:    "9.4",
		Conclusion:   "The project highlights the importance of building scalable, decoupled, and fault-tolerant systems in modern software development. Through the practical application of technologies like REST, RabbitMQ, Python, and Docker, this project offers insights into real-world software engineering challenges and solutions.",
		Link:         "https://github.com/lsig/Microservice-Architecture-Project2",
		Video:        "https://www.loom.com/embed/ebb63eb09f2d45d4882aef502a547ac1?sid=ab62d301-918d-4c3d-87ae-d83246cb8be8",
		ButtonText:   "View Project",
	},
	{
		Title:        "Boosting Question-Answering by Standardizing Answer Spans",
		Introduction: "This research delves into the realm of question-answering (QA) models for low-resource languages, specifically focusing on the challenges and opportunities presented by such languages. It emphasizes the critical role of data quality and annotator consistency in developing robust QA systems. Using the Icelandic span-prediction QA dataset RUQuAD as a case study, the research explores methods to enhance the performance of QA models in these less-represented linguistic contexts. This approach is vital for advancing language technology in diverse linguistic landscapes and offers insights into tailored model training and data annotation strategies for similar low-resource languages.",
		Item_one:     "Dataset Standardization: Standardization of the RUQuAD dataset to address inconsistencies and enhance data quality.",
		Item_two:     "Model Fine-tuning: Fine-tuning of the IceBERT model on both standardized and unstandardized versions of RUQuAD.",
		Item_three:   "Performance Evaluation: Demonstrating significant improvement in model performance with standardized data.",
		Tech:         "BERT, NLP, Data Standardization",
		TotalTime:    "300+",
		Size:         "3 researchers",
		Enjoyment:    "9.1",
		Conclusion:   "The research underscores the pivotal role of data quality, rather than mere quantity, in the development of question-answering (QA) models for low-resource languages. It demonstrates that standardizing data significantly enhances the effectiveness of these models. This finding is particularly crucial for languages with limited resources, where the quality of data can have a more pronounced impact on the performance of QA systems. This research advocates for a focused approach toward data curation and consistency in the field of language technology.",
		Link:         "http://localhost:3000/static/docs/RUQuAD.pdf",
		Video:        "https://www.loom.com/embed/3d6ba4a36c9246d0b9f53cbc13e403b1?sid=903e2403-4f8a-4ca3-b752-11a44346d095",
		ButtonText:   "View Paper",
	},
}
