/** @type {import('tailwindcss').Config} */
module.exports = {
    content: ["./view/**/*.templ", "./view/components/*.templ"],
    theme: {
        extend: {
            animation: {
                fade: "fadeIn 1.5s ease-in-out",
            },
            keyframes: {
                fadeIn: {
                    from: { opacity: 0 },
                    to: { opacity: 1 },
                },
            },
        },
    },
    plugins: [
        require("@tailwindcss/forms"),
        require("@tailwindcss/typography"),
    ],
    corePlugins: {
        preflight: true,
    },
};
