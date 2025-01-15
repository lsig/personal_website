/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./view/**/*.templ", "./view/components/*.templ"],
  darkMode: "class",
  theme: {
    extend: {
      animation: {
        fade: "fadeIn 1.5s ease-in-out",
        "fade-in": "fadeIn 1s ease-in",
        "fade-in-delayed": "fadeIn 1s ease-in 0.5s forwards",
        gradient: "gradient 3s ease infinite",
        pulse: "pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite",
        typing: "typing 2s steps(20), blink .7s step-end infinite alternate",
        "type-command1": "typing 1s steps(20)",
        "type-command2": "typing 1s steps(20) 1.5s", // Start typing after block appears
        "type-command3": "typing 1s steps(20) 3.5s", // Start typing after previous block finishes
        "reveal-line1": "fadeIn 0.1s linear 0.4s forwards",
        "reveal-block2": "fadeIn 0.1s ease-in 1.5s forwards",
        "reveal-line2": "fadeIn 0.1s ease-in 2s forwards", // After command2 typing
        "reveal-block3": "fadeIn 0.1s ease-in 3.5s forwards",
        "reveal-line3": "fadeIn 0.1s ease-in 5s forwards", // After command3 typing
        blink: "blink .7s step-end infinite alternate",
      },
      keyframes: {
        fadeIn: {
          from: { opacity: 0 },
          to: { opacity: 1 },
        },
        gradient: {
          "0%, 100%": {
            "background-size": "200% 200%",
            "background-position": "left center",
          },
          "50%": {
            "background-size": "200% 200%",
            "background-position": "right center",
          },
        },
        typing: {
          from: { width: "0" },
          to: { width: "70%" },
        },
        blink: {
          "50%": { borderColor: "transparent" },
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
        sans: ["Hanke Grotesk", "sans-serif"],
      },
    },
  },
  plugins: [
    require("@tailwindcss/forms"),
    require("@tailwindcss/typography"),
    require("daisyui"),
  ],
  corePlugins: {
    preflight: true,
  },
};
