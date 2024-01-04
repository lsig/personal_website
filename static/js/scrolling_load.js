document.addEventListener("htmx:load", (event) => {
    const observer = new IntersectionObserver(
        (entries, observer) => {
            entries.forEach((entry) => {
                if (entry.isIntersecting) {
                    entry.target.classList.add("opacity-100");
                    entry.target.classList.remove("opacity-0");
                } else {
                    entry.target.classList.remove("opacity-100");
                    entry.target.classList.add("opacity-0");
                }
            });
        },
        { threshold: 0 },
    );

    document.querySelectorAll(".timeline-item").forEach((item) => {
        observer.observe(item);
    });
});
