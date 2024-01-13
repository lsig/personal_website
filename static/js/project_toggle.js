function showContent(clickedLink) {
  const contentId = clickedLink.getAttribute("href");
  const id = contentId.slice(1);
  const contentElement = document.getElementById(id);
  // Hide all content panels initially
  const contentPanels = document.querySelectorAll("#intro,#tech,#conclusion");
  contentPanels.forEach((panel) => panel.classList.add("hidden"));

  const tabs = document.querySelectorAll(".tab");
  console.log(tabs);
  tabs.forEach((panel) => {
    panel.classList.remove("text-blue-600");
    panel.classList.remove("dark:text-blue-500");
    panel.classList.remove("border-blue-600");
    panel.classList.remove("dark:border-blue-500");

    panel.classList.add("border-transparent");
    panel.classList.add("hover:text-gray-600");
    panel.classList.add("hover:border-gray-300");
    panel.classList.add("dark:hover:text-gray-300");
  });

  clickedLink.classList.remove("border-transparent");
  clickedLink.classList.remove("hover:text-gray-600");
  clickedLink.classList.remove("hover:border-gray-300");
  clickedLink.classList.remove("dark:hover:text-gray-300");

  clickedLink.classList.add("text-blue-600");
  clickedLink.classList.add("dark:text-blue-500");
  clickedLink.classList.add("border-blue-600");
  clickedLink.classList.add("dark:border-blue-500");

  // Show the clicked content panel and remove the hidden class
  contentElement.classList.remove("hidden");
}
