/** @type {import('tailwindcss').Config} */
module.exports = {
    content: ["./view/**/*.templ", "./view/components/*.templ"],
    theme: {
        extend: {},
    },
    plugins: [
        require("@tailwindcss/forms"),
        require("@tailwindcss/typography"),
    ],
    corePlugins: {
        preflight: true,
    },
};
