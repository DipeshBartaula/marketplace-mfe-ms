/** @type {import('tailwindcss').Config} */
module.exports = {
  darkMode: "className",
  theme: {
    extend: {
      colors: {
        "on-surface-variant": "#444748",
        "secondary-fixed": "#e3e2e0",
        "inverse-on-surface": "#f3f0ef",
        "surface-variant": "#e4e2e1",
        "on-secondary": "#ffffff",
        "background": "#fcf9f8",
        "surface-tint": "#5f5e5e",
        "secondary-container": "#e0dfde",
        "on-tertiary": "#ffffff",
        "on-error": "#ffffff",
        "on-primary-fixed": "#1c1b1b",
        "on-tertiary-fixed-variant": "#5d4201",
        "on-tertiary-fixed": "#261900",
        "surface-dim": "#dcd9d9",
        "surface-container-low": "#f6f3f2",
        "primary-fixed-dim": "#c9c6c5",
        "on-secondary-fixed": "#1a1c1b",
        "tertiary-container": "#261900",
        "on-primary-container": "#858383",
        "outline-variant": "#c4c7c7",
        "on-primary-fixed-variant": "#474646",
        "error": "#ba1a1a",
        "surface": "#fcf9f8",
        "surface-bright": "#fcf9f8",
        "on-background": "#1b1c1c",
        "outline": "#747878",
        "surface-container": "#f0eded",
        "on-surface": "#1b1c1c",
        "tertiary-fixed": "#ffdea5",
        "primary": "#000000",
        "inverse-surface": "#303030",
        "on-error-container": "#93000a",
        "tertiary-fixed-dim": "#e9c176",
        "on-secondary-container": "#626361",
        "surface-container-highest": "#e4e2e1",
        "surface-container-high": "#eae7e7",
        "secondary": "#5e5e5d",
        "secondary-fixed-dim": "#c7c6c5",
        "tertiary": "#000000",
        "primary-fixed": "#e5e2e1",
        "inverse-primary": "#c9c6c5",
        "on-tertiary-container": "#a17f3b",
        "error-container": "#ffdad6",
        "on-primary": "#ffffff",
        "surface-container-lowest": "#ffffff",
        "on-secondary-fixed-variant": "#464746",
        "primary-container": "#1c1b1b"
      },
      borderRadius: {
        DEFAULT: "0.25rem",
        lg: "0.5rem",
        xl: "0.75rem",
        full: "9999px"
      },
      spacing: {
        "container-max": "1440px",
        "margin-edge": "64px",
        "section-gap": "160px",
        unit: "8px",
        gutter: "32px"
      },
      fontFamily: {
        "body-lg": ["Inter"],
        "label-caps": ["Inter"],
        "headline-md": ["Noto Serif"],
        "headline-lg": ["Noto Serif"],
        "display-xl": ["Noto Serif"],
        "body-md": ["Inter"]
      },
      fontSize: {
        "body-lg": ["18px", {"lineHeight": "32px", "letterSpacing": "0.01em", "fontWeight": "400"}],
        "label-caps": ["12px", {"lineHeight": "16px", "letterSpacing": "0.15em", "fontWeight": "600"}],
        "headline-md": ["32px", {"lineHeight": "40px", "fontWeight": "400"}],
        "headline-lg": ["48px", {"lineHeight": "56px", "letterSpacing": "-0.02em", "fontWeight": "400"}],
        "display-xl": ["84px", {"lineHeight": "92px", "letterSpacing": "-0.04em", "fontWeight": "300"}],
        "body-md": ["16px", {"lineHeight": "24px", "fontWeight": "400"}]
      }
    }
  }
}