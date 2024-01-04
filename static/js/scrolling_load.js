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

document.addEventListener("htmx:load", (event) => {
    const observer = new IntersectionObserver(
        (entries, observer) => {
            entries.forEach((entry) => {
                if (entry.isIntersecting) {
                    entry.target.classList.add("opacity-100");
                    entry.target.classList.add("blur-0");
                    entry.target.classList.add("-translate-x-0");
                    entry.target.classList.remove("-translate-x-full");
                    entry.target.classList.remove("opacity-0");
                    entry.target.classList.remove("blur-sm");
                } else {
                    entry.target.classList.remove("opacity-100");
                    entry.target.classList.add("opacity-0");
                }
            });
        },
        { threshold: 0 },
    );

    document.querySelectorAll(".card").forEach((item) => {
        observer.observe(item);
    });
});
