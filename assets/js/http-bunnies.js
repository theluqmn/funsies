const baseApiUrl = "https://theluqmn.hackclub.app/funsies/api/http-bunnies";
const copyTemplateUrl = `${baseApiUrl}/:code`;
const bunniesList = document.getElementById("bunnies-list");
const copyButton = document.getElementById("copy-btn");

const supportedCodes = [
    "100", "101", "102", "103",
    "200", "201", "202", "203", "204", "205", "206", "207", "208", "214", "226",
];

// button to copy URL to clipboard
if (copyButton) {
    copyButton.addEventListener("click", async () => {
        try {
            await navigator.clipboard.writeText(copyTemplateUrl);
            copyButton.textContent = "Copied!";
            setTimeout(() => {
                copyButton.textContent = "Copy";
            }, 1500);
        } catch {
            copyButton.textContent = "Copy";
        }
    });
}

// function to render all the bunnies on the HTML
function renderBunnies() {
    if (!bunniesList) {
        return;
    }

    bunniesList.replaceChildren();

    if (supportedCodes.length === 0) {
        const emptyMsg = document.createElement("p");
        emptyMsg.className = "text-lg text-[rgb(62,71,87)]";
        emptyMsg.textContent = "No HTTP bunnies found.";
        bunniesList.appendChild(emptyMsg);
        return;
    }

    supportedCodes.forEach((code) => {
        const img = document.createElement("img");
        img.src = `${baseApiUrl}/${code}`;
        img.alt = `HTTP ${code} bunny`;
        img.loading = "lazy";
        img.className = "w-full rounded-md";

        img.addEventListener("error", () => {
            const fallback = document.createElement("p");
            fallback.className = "text-sm text-[rgb(62,71,87)]";
            fallback.textContent = `Image for status ${code} could not be loaded.`;
            img.replaceWith(fallback);
        });

        bunniesList.appendChild(img);
    });
}

renderBunnies();
