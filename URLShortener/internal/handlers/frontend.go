package handlers

import (
	"fmt"
	"net/http"
)

func Ui() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
		
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>URL Shortener</title>

    <style>
        @property --angle {
            syntax: "<angle>";
            initial-value: 0deg;
            inherits: false;
        }

        * {
            box-sizing: border-box;
        }

        :root {
            --bg-void: #0b0d12;
            --surface: rgba(20, 23, 31, 0.78);
            --surface-input: rgba(12, 14, 20, 0.85);
            --border-dim: rgba(164, 174, 204, 0.12);
            --text-main: #d8dce6;
            --text-muted: #7d8596;
            --accent: #8f7ee6;
            --accent-hover: #a092ec;
            --sage: #7ab89e;
            --danger: #d47a7a;
        }

        body {
            min-height: 100vh;
            margin: 0;
            padding: 24px;
            background-color: var(--bg-void);
            color: var(--text-main);
            font-family: "Segoe UI", system-ui, -apple-system, sans-serif;
            display: flex;
            align-items: center;
            justify-content: center;
            overflow: hidden;
            perspective: 1100px;
        }

        /* Subtle receding spatial grid */
        body::before {
            content: "";
            position: fixed;
            inset: 0;
            background-image:
                linear-gradient(rgba(143, 126, 230, 0.045) 1px, transparent 1px),
                linear-gradient(90deg, rgba(143, 126, 230, 0.045) 1px, transparent 1px);
            background-size: 42px 42px;
            mask-image: radial-gradient(circle at center, black 25%, transparent 78%);
            -webkit-mask-image: radial-gradient(circle at center, black 25%, transparent 78%);
            pointer-events: none;
        }

        /* Dim ambient nebula orbs */
        body::after {
            content: "";
            position: fixed;
            width: 620px;
            height: 620px;
            border-radius: 50%;
            background: radial-gradient(circle, rgba(114, 96, 204, 0.14) 0%, rgba(122, 184, 158, 0.05) 45%, transparent 70%);
            filter: blur(40px);
            animation: drift 14s ease-in-out infinite alternate;
            pointer-events: none;
        }

        /* Rotating border-beam wrapper */
        .portal-frame {
            position: relative;
            z-index: 1;
            width: 100%;
            max-width: 490px;
            padding: 1.5px;
            border-radius: 26px;
            background: conic-gradient(
                from var(--angle),
                transparent 0deg,
                transparent 260deg,
                rgba(143, 126, 230, 0.45) 310deg,
                rgba(122, 184, 158, 0.35) 340deg,
                transparent 360deg
            );
            animation: orbit 9s linear infinite;
            transform-style: preserve-3d;
            transition: transform 0.18s ease-out;
            box-shadow: 0 30px 90px rgba(0, 0, 0, 0.65);
        }

        .container {
            position: relative;
            width: 100%;
            padding: 44px;
            background: var(--surface);
            backdrop-filter: blur(22px);
            -webkit-backdrop-filter: blur(22px);
            border-radius: 25px;
            border: 1px solid var(--border-dim);
            overflow: hidden;
        }

        /* Cursor-tracking dim spotlight */
        .container::before {
            content: "";
            position: absolute;
            inset: 0;
            background: radial-gradient(
                360px circle at var(--mx, 50%) var(--my, 50%),
                rgba(143, 126, 230, 0.1),
                transparent 65%
            );
            pointer-events: none;
            transition: opacity 0.3s ease;
        }

        /* Heading */
        h2 {
            position: relative;
            margin: 0;
            font-size: clamp(32px, 6.5vw, 42px);
            line-height: 1.05;
            letter-spacing: -1.8px;
            font-weight: 750;
            background: linear-gradient(135deg, #e4e7f0 20%, #998ce0 100%);
            -webkit-background-clip: text;
            background-clip: text;
            color: transparent;
        }

        .subtitle {
            position: relative;
            margin: 12px 0 32px;
            color: var(--text-muted);
            font-size: 14px;
            line-height: 1.6;
        }

        /* Form */
        form {
            position: relative;
            display: flex;
            flex-direction: column;
            gap: 14px;
        }

        input {
            width: 100%;
            padding: 17px 18px;
            background: var(--surface-input);
            color: var(--text-main);
            border: 1px solid var(--border-dim);
            border-radius: 14px;
            outline: none;
            font-size: 15px;
            transition: border-color 0.25s ease, box-shadow 0.25s ease, background 0.25s ease;
        }

        input::placeholder {
            color: #505768;
        }

        input:focus {
            background: #0e1118;
            border-color: rgba(143, 126, 230, 0.55);
            box-shadow: 0 0 0 4px rgba(143, 126, 230, 0.12);
        }

        /* Primary Button */
        #submitBtn {
            position: relative;
            padding: 16px;
            background: linear-gradient(135deg, #6e5cc4 0%, #5747a8 100%);
            color: #eceef5;
            border: 1px solid rgba(180, 168, 240, 0.2);
            border-radius: 14px;
            font-size: 15px;
            font-weight: 650;
            letter-spacing: 0.2px;
            cursor: pointer;
            transition: transform 0.2s ease, box-shadow 0.25s ease, filter 0.25s ease;
        }

        #submitBtn:hover {
            filter: brightness(1.08);
            transform: translateY(-1.5px);
            box-shadow: 0 12px 30px rgba(110, 92, 196, 0.28);
        }

        #submitBtn:active {
            transform: translateY(0);
        }

        #submitBtn:disabled {
            opacity: 0.55;
            cursor: wait;
            transform: none;
            box-shadow: none;
        }

        /* Result Box */
        #resultBox {
            position: relative;
            display: none;
            margin-top: 24px;
            padding: 18px;
            background: rgba(122, 184, 158, 0.06);
            border: 1px solid rgba(122, 184, 158, 0.22);
            border-radius: 15px;
            animation: appear 0.35s cubic-bezier(0.22, 1, 0.36, 1);
        }

        #resultBox p {
            margin: 0 0 10px;
            color: var(--sage);
            font-size: 11px;
            font-weight: 700;
            text-transform: uppercase;
            letter-spacing: 1.4px;
        }

        .result-row {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 12px;
        }

        #result {
            color: #c7d1e8;
            font-size: 14.5px;
            font-weight: 550;
            overflow-wrap: anywhere;
            text-decoration: none;
            transition: color 0.2s ease;
        }

        #result:hover {
            color: var(--accent-hover);
            text-decoration: underline;
        }

        #copyBtn {
            flex-shrink: 0;
            padding: 8px 13px;
            background: rgba(143, 126, 230, 0.12);
            color: #c9c1f2;
            border: 1px solid rgba(143, 126, 230, 0.28);
            border-radius: 9px;
            font-size: 12px;
            font-weight: 600;
            cursor: pointer;
            transition: background 0.2s ease, border-color 0.2s ease;
        }

        #copyBtn:hover {
            background: rgba(143, 126, 230, 0.22);
            border-color: rgba(143, 126, 230, 0.45);
        }

        /* Error */
        #message {
            position: relative;
            display: none;
            margin-top: 16px;
            padding: 12px 14px;
            background: rgba(212, 122, 122, 0.09);
            border: 1px solid rgba(212, 122, 122, 0.25);
            border-radius: 12px;
            color: var(--danger);
            font-size: 13px;
            text-align: center;
        }

        @keyframes orbit {
            to {
                --angle: 360deg;
            }
        }

        @keyframes drift {
            from {
                transform: translate(-12%, -10%) scale(0.95);
            }
            to {
                transform: translate(12%, 10%) scale(1.08);
            }
        }

        @keyframes appear {
            from {
                opacity: 0;
                transform: translateY(10px) scale(0.98);
            }
            to {
                opacity: 1;
                transform: translateY(0) scale(1);
            }
        }

        @media (max-width: 480px) {
            .container {
                padding: 30px 22px;
            }
            .result-row {
                flex-direction: column;
                align-items: flex-start;
            }
        }
    </style>
</head>

<body>

    <div class="portal-frame" id="portal">
        <main class="container" id="card">
            <h2>URL Shortener</h2>
            <p class="subtitle">Collapse long links into compact, instant redirects.</p>

            <form id="shortenForm">
                <input
                    type="url"
                    id="url"
                    placeholder="https://example.com/very-long-url"
                    required
                >

                <button type="submit" id="submitBtn">
                    Shorten URL
                </button>
            </form>

            <div id="resultBox">
                <p>Shortened Link</p>
                <div class="result-row">
                    <a id="result" target="_blank" rel="noopener noreferrer"></a>
                    <button type="button" id="copyBtn">Copy</button>
                </div>
            </div>

            <div id="message"></div>
        </main>
    </div>

    <script>
        const portal = document.getElementById("portal");
        const card = document.getElementById("card");
        const form = document.getElementById("shortenForm");
        const result = document.getElementById("result");
        const resultBox = document.getElementById("resultBox");
        const copyBtn = document.getElementById("copyBtn");
        const message = document.getElementById("message");
        const submitBtn = document.getElementById("submitBtn");

        // Subtle 3D tilt + cursor spotlight
        portal.addEventListener("mousemove", (e) => {
            const rect = portal.getBoundingClientRect();
            const x = e.clientX - rect.left;
            const y = e.clientY - rect.top;

            card.style.setProperty("--mx", x + "px");
            card.style.setProperty("--my", y + "px");

            const rotateY = ((x / rect.width) - 0.5) * 6;
            const rotateX = ((y / rect.height) - 0.5) * -6;
            portal.style.transform = "rotateX(" + rotateX + "deg) rotateY(" + rotateY + "deg)";
        });

        portal.addEventListener("mouseleave", () => {
            portal.style.transform = "rotateX(0deg) rotateY(0deg)";
        });

        // Copy to clipboard
        copyBtn.addEventListener("click", async () => {
            if (!result.href) return;
            try {
                await navigator.clipboard.writeText(result.href);
                copyBtn.textContent = "Copied";
                setTimeout(() => {
                    copyBtn.textContent = "Copy";
                }, 1500);
            } catch (_) {
                copyBtn.textContent = "Failed";
            }
        });

        // Shorten handler
        form.addEventListener("submit", async (e) => {
            e.preventDefault();

            const orgurl = document.getElementById("url").value.trim();

            submitBtn.disabled = true;
            submitBtn.textContent = "Compressing...";
            resultBox.style.display = "none";
            message.style.display = "none";

            try {
                const response = await fetch("/shorten", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: JSON.stringify({ url: orgurl })
                });

                const rawText = (await response.text()).trim();

                if (!response.ok) {
                    throw new Error(rawText || "Something went wrong.");
                }

                let shortURL = rawText;
                try {
                    shortURL = JSON.parse(rawText);
                } catch (_) {
                    // Fallback if server returns plain text
                }

                const fullURL = shortURL.startsWith("http://") || shortURL.startsWith("https://")
                    ? shortURL
                    : "http://" + shortURL;

                result.href = fullURL;
                result.textContent = fullURL;
                copyBtn.textContent = "Copy";
                resultBox.style.display = "block";

            } catch (error) {
                message.textContent = error.message;
                message.style.display = "block";

            } finally {
                submitBtn.disabled = false;
                submitBtn.textContent = "Shorten URL";
            }
        });
    </script>

</body>
</html>


		`)
	}
}
