const apiURL = "https://theluqmn.hackclub.app/funsies/api/quotes"
const quotesList = document.getElementById("quotes-list")
const copyButton = document.getElementById("copy-btn")

// button to copy URL to clipboard
if (copyButton) {
    copyButton.addEventListener("click", async () => {
        try {
            await navigator.clipboard.writeText(apiURL)
            copyButton.textContent = "Copied!"
            setTimeout(() => {
                copyButton.textContent = "Copy"
            }, 1500)
        } catch {
            copyButton.textContent = "Copy"
        }
    })
}

// function to load quotes
async function loadQuotes() {
    if (!quotesList) {
        return
    }

    try {
        const response = await fetch(apiURL)
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}`)
        }

        const quotes = await response.json()
        quotesList.replaceChildren()

        if (!Array.isArray(quotes) || quotes.length === 0) {
            const emptyMsg = document.createElement("p")
            emptyMsg.className = "text-lg text-[rgb(62,71,87)]"
            emptyMsg.textContent = "No quotes found."
            quotesList.appendChild(emptyMsg)
            return
        }

        quotes.forEach((quote) => {
            const card = document.createElement("article")
            card.className = "p-5 flex flex-col gap-2 rounded-md bg-[rgb(55,65,81)] text-[rgb(249,250,251)]"

            const content = document.createElement("p")
            content.className = "text-xl leading-relaxed"
            content.textContent = `"${quote.content}"`

            const meta = document.createElement("div")
            meta.className = "flex flex-wrap items-center justify-between gap-2 text-sm text-[rgb(191,219,254)]"

            const author = document.createElement("span")
            author.className = "font-semibold"
            author.textContent = `- ${quote.author}`

            meta.append(author)
            card.append(content, meta)
            quotesList.appendChild(card)
        })
        
    } catch {
        quotesList.replaceChildren()
        const errorMsg = document.createElement("p")
        errorMsg.className = "text-lg text-[rgb(62,71,87)]"
        errorMsg.textContent = "Could not load quotes right now."
        quotesList.appendChild(errorMsg)
    }
}
