/** @type {import('tailwindcss').Config} */
module.exports = {
    content: ["./view/**/*.templ", "./view/components/*.templ"],
    darkMode: 'class',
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
            dropShadow: {
                glow: [
                    "0 0px 20px rgba(125, 211, 252, 0.35)",
                    "0 0px 65px rgba(125, 211, 252, 0.2)",
                ],
            },
            boxShadow: {
                "top-glow": "0 -5px 10px -5px rgba(125, 211, 252, 0.5)",
                "border-glow": "0 0 10px rgba(125, 211, 252, 0.5)",
            },
            fontFamily: {
        sans: ['Hanke Grotesk', 'sans-serif'],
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
