# 🏗️ Parserbooks

A full-stack construction and project management app for tracking project financials, labour, materials, maintenance, and invoice entry.

---

## ⚡ Getting Started

1. Install [Docker](https://www.docker.com/products/docker-desktop/).
2. From the project root, run:

   ```bash
   docker compose up --build
   ```

   This starts the database, Adminer, the backend API, and the frontend.

| Service | URL |
|---|---|
| Frontend | http://localhost:5173 |
| Backend API | http://localhost:8080 |
| Postgres | localhost:5432 |
| Adminer (DB UI) | http://localhost:8081 |

---

## 🚀 Features

### 📊 Project Management
* **Project Summary** — tracks projects, materials, and labour from Postgres, with contract values, variations, material/labour costs, and profit/margin.
* **Project Summary Entry** — create projects, add labour entries, add material entries.
* **Maintenance Schedule** — add, view, and delete property maintenance records.

### 🤖 AI-Assisted Entry
* **Invoice Scanner** — upload an invoice PDF and the backend extracts its text and sends it to Google Gemini to pull out supplier, date, invoice number, and line items, ready to drop into the materials register.
* **Excel Ingestion** — on the Import from Excel page:
  * **Project Details** — the spreadsheet is parsed cell by cell and sent to Gemini, which returns project name, client, address, dates, contract amounts, actual costs, and profit/margin as JSON. The backend encodes it into a Go struct and sends it to the frontend, where it fills in the project preview form. Dates are converted to `yyyy-mm-dd` so the date inputs can show them. Every field in the form can be edited before saving.
  * **Materials** — each row is read with its cells kept together, then the rows are split into 15 chunks and sent to Gemini at the same time in 15 goroutines. The results are stitched back together and returned in one response: about 3 seconds for 1,000 materials (see "The road to 3 seconds" below). Gemini returns product code, date, supplier, invoice, quantity, description, unit price, total, whether the total includes GST, and the sheet's markup. The first and last rows of the sheet are sent along as context only, so Gemini can find the markup without turning those rows into items.
    * The rows appear in a table with Ex GST, Net Ex GST, GST, Total, and Total With Markup worked out per item, plus cards for Total Ex GST, Total Inc GST, and Total Inc GST With Markup.
    * The table shows 10 items per page, with Prev/Next buttons and a page number box, and can be searched by description.
    * Date, product code, supplier, invoice, description, quantity, and markup can be edited in place. The cells look like plain text, and the worked-out columns and totals update as you edit.
  * **Labour** — the labour sheet goes through the same goroutine pipeline as Materials: rows are kept whole, split into 15 chunks, and sent to Gemini in parallel goroutines, with a mutex around the shared results. Gemini returns date, worker, rate, hours, total, type, and notes for each row, using a labour-specific prompt with the same strict rules (no guessing between columns, `""` or `0` for missing fields, never null).
    * The rows appear in a table that shows 10 items per page, with the same page controls as Materials.
    * A Total card adds up every row's total, so it matches the sheet.
    * Every field can be edited in place, and Type is a dropdown of Normal or Overtime.
  * **Normal and variation uploads** — the Materials and Labour upload cards each have a Normal / Variation toggle. Its setting is sent with the file, and the backend tags every item from that upload as variation or not. Materials and labour uploaded as variation also show up under the Variation tab:
    * **Variation materials** get the same three totals cards as Materials (Total Ex GST, Total Inc GST, Total Inc GST With Markup), can be searched by description, and show Ex GST, GST, and Total for each item.
    * **Variation labour** gets the same Total card as Labour.
  * **AI fallback** — materials and labour chunks go to Gemini (`gemini-3.5-flash-lite`) first. If a Gemini request fails, that chunk is sent with the same prompt to `openai/gpt-oss-20b` on Groq, through its OpenAI-compatible API and the `openai-go` SDK. If Groq fails as well, that chunk is skipped.
  * **Save to Project Summary** — once the project, materials, and labour have been checked and edited on the Import from Excel page, the **Save to Project Summary** button writes them to Postgres. It creates one project UUID, then sends the project to `/add/project/{projectId}`, each material to `/add/material/{projectId}`, and each labour row to `/add/labour/{projectId}`, all under that one ID.
  * **Upload cooldown** — while a materials or labour file is processing, its card shows a loading spinner. Once the results arrive, every upload card is locked for 60 seconds behind a countdown bar, so the next upload doesn't go over Gemini's 15 requests per minute.
  * **Exact math** — totals are worked out from unrounded values and only rounded to 2 decimals when shown on screen, so they stay as close to the spreadsheet as possible. Expenses are stored unrounded for the same reason.

### 📅 Operations & Accounting
* **Work Calendar** — daily worker hours and project assignments.
* **Quotations Register** — client quotes, references, statuses, sent-via channels.
* **Request for Quotation (RFQ)** — a page for pasting client emails and drafting a quote from them; currently a static layout, not wired to extraction or the Quotations register yet.
* **Accounts Payable & Expenses** — supplier bills and operating expenses, with GST calculation.
* **Payroll** — employee records, rates, PAYG, super.

---

## ⏱️ The road to 3 seconds: 1,000 materials

Materials ingestion has been rebuilt three times. The current version sends **1,000 materials to Gemini and gets every one of them back in about 3 seconds**.

```mermaid
flowchart LR
    S1["<b>1 · One request</b><br/>whole sheet → Gemini<br/>⏱️ 35–38s"]
    S2["<b>2 · Goroutines</b><br/>15 chunks, 150 ms apart<br/>⏱️ 7s"]
    S3["<b>3 · asynq + Redis</b><br/>15 queued tasks<br/>⏱️ ~12s to reach Gemini<br/>+ ~10s per worker"]
    S4["<b>4 · Goroutines, done properly</b><br/>no stagger · mutex · pointers<br/>⏱️ ~3s for 1,000 materials"]
    S1 -- "split into 15 chunks" --> S2
    S2 -- "move chunks onto a job queue" --> S3
    S3 -- "rip out asynq" --> S4
    style S3 fill:#fde2e2,stroke:#c0392b
    style S4 fill:#dff5e1,stroke:#27ae60
```

### Stage 1: one request (35–38s)

The whole sheet went to Gemini in a single request, and the backend waited for one large response.

```mermaid
flowchart LR
    A["📄 .xlsx upload"] --> B["Read every cell<br/>Row: r Col: c Value: v"]
    B --> C["Whole sheet<br/>in one prompt"]
    C --> AI["🤖 Gemini<br/>1 request"]
    AI -- "35–38s later" --> J["JSON"]
    J --> F["⚛️ Frontend"]
```

### Stage 2: splitting the sheet (7s)

The rows were split into 15 chunks, one for each request Gemini's free tier allows per minute. Each chunk ran in its own goroutine, and the goroutines were started 150 ms apart so the requests wouldn't all land at once. A `sync.WaitGroup` held the response until all of them were done. This brought it down to 7 seconds, **80% faster**.

```mermaid
sequenceDiagram
    participant H as analyzeMaterials
    participant G1 as goroutine 1
    participant G15 as goroutine 15
    participant AI as Gemini

    Note over G1,G15: 15 goroutines in total, 2–14 are left out here
    H->>G1: go func(1)
    H->>G15: go func(15)
    par
        G1->>G1: sleep 150 ms
        G1->>AI: chunk 1
        AI-->>G1: JSON
        G1->>H: append to responses, wg.Done()
    and
        G15->>G15: sleep 15 × 150 ms = 2.25 s
        G15->>AI: chunk 15
        AI-->>G15: JSON
        G15->>H: append to responses, wg.Done()
    end
    H->>H: wg.Wait() returns
    H-->>H: encode responses to the frontend
```

### Stage 3: asynq and Redis (~12s + ~10s per worker)

Next, I moved the chunks onto [asynq](https://github.com/hibiken/asynq), a Redis-backed job queue. The handler queued each chunk as an `analyze:materials` task and returned straight away. A pool of 15 workers picked the tasks up, sent them to Gemini, worked out Ex GST, Net, GST, and Total, and wrote each item into the `materials` table with the upload's `temporary_id`.

It worked, but it was slow. A chunk sat for about **12 seconds** before its request reached Gemini, then each worker took about **10 more seconds** to finish. The queue added overhead that 15 short requests didn't need, so it ended up slower than the 7-second goroutine version it replaced.

```mermaid
sequenceDiagram
    participant H as analyzeMaterials
    participant R as Redis
    participant W as asynq workers<br/>(Concurrency 15)
    participant AI as Gemini
    participant DB as Postgres

    loop 15 chunks
        H->>R: client.Enqueue(analyze:materials task)
    end
    H-->>H: returns to the frontend, no items
    R->>W: worker picks up a task
    Note over R,AI: ~12s before the request reaches Gemini
    W->>AI: chunk + first and last rows
    AI-->>W: JSON
    Note over W,DB: ~10s per worker to finish its chunk
    loop each item
        W->>DB: INSERT INTO materials<br/>(temporary = true, temporary_id)
    end
```

### Stage 4: plain goroutines, done properly (~3s for 1,000 materials)

So I ripped out asynq and went back to goroutines, this time without the 150 ms stagger and with the shared state handled correctly:

* **`sync.WaitGroup`**: `wg.Add(1)` runs before each `go processMaterials(...)`, the worker calls `defer wg.Done()`, and the handler blocks on `wg.Wait()` until all 15 have finished.
* **Pointers**: the results slice, the WaitGroup, and the mutex are passed as pointers (`&responses`, `&wg`, `&mu`), so each worker updates the real values rather than copies that are thrown away when it returns.
* **`sync.Mutex`**: each worker locks the mutex before appending its items to the shared slice, so two workers can't overwrite each other's results.

```mermaid
sequenceDiagram
    participant H as analyzeMaterials
    participant G1 as processMaterials 1
    participant G15 as processMaterials 15
    participant AI as Gemini
    participant S as responses<br/>(shared slice)

    Note over G1,G15: 15 goroutines in total, 2–14 are left out here
    H->>H: wg.Add(1)
    H->>G1: go processMaterials(chunk 1, &wg, &responses, &mu)
    H->>H: wg.Add(1)
    H->>G15: go processMaterials(chunk 15, &wg, &responses, &mu)
    par all start at once
        G1->>AI: chunk 1 + first and last rows
        AI-->>G1: strict JSON (or Groq gpt-oss-20b if Gemini fails)
        G1->>G1: convert dates, tag isVariation
        G1->>S: mu.Lock(), append, mu.Unlock()
        G1->>H: wg.Done()
    and
        G15->>AI: chunk 15 + first and last rows
        AI-->>G15: strict JSON
        G15->>G15: convert dates, tag isVariation
        G15->>S: mu.Lock(), append, mu.Unlock()
        G15->>H: wg.Done()
    end
    H->>H: wg.Wait() returns
    H->>S: read the stitched results
    H-->>H: encode 1,000 materials to the frontend (~3s total)
```

**What changed besides speed:** the asynq version saved materials to Postgres as they came back. The goroutine version returns them to the frontend instead, so they can be checked and edited first. Saving now happens when you press **Save to Project Summary** (see below). Gemini's 15-requests-per-minute limit still applies, so uploads are still locked for 60 seconds afterwards.

---

## 🔀 How an upload flows

Every materials or labour upload follows the same path, from the Normal / Variation toggle to the 60-second lock:

```mermaid
sequenceDiagram
    actor U as User
    participant FE as Import from Excel page
    participant BE as Go backend
    participant AI as Gemini

    U->>FE: Pick Normal or Variation, then upload a sheet
    FE->>FE: Show loading spinner on the card
    FE->>BE: POST /analyze/materials/{id} or /analyze/labour<br/>(file + type = normal or variation)
    BE->>BE: Read cells, keep rows whole, split into 15 chunks
    par 15 goroutines
        BE->>AI: Chunk + first and last rows as context
        AI-->>BE: JSON items
    end
    BE->>BE: Tag every item with isVariation, stitch the chunks together
    BE-->>FE: All items combined
    FE->>FE: Fill tables, work out totals
    FE->>FE: Lock every upload card for 60 s
    Note over FE,AI: Gemini's free tier allows 15 requests per minute,<br/>so the lock lets it reset before the next upload
```

Once the items arrive, the `isVariation` tag decides which tabs they show up in:

```mermaid
flowchart TD
    M["Materials items"] --> MT["Materials tab<br/>all items · 3 totals cards<br/>search · 10 per page · editable"]
    M -- "isVariation" --> VM["Variation → Materials<br/>3 totals cards · search"]
    L["Labour items"] --> LT["Labour tab<br/>all items · Total card<br/>10 per page · editable"]
    L -- "isVariation" --> VL["Variation → Labour<br/>Total card"]
```

Pressing **Save to Project Summary** writes everything on the page to Postgres under one project ID:

```mermaid
sequenceDiagram
    actor U as User
    participant FE as Import from Excel page
    participant BE as Go backend
    participant DB as Postgres

    U->>FE: Click Save to Project Summary
    FE->>FE: projectId = uuidv4()
    par project
        FE->>BE: POST /add/project/{projectId}
        BE->>DB: INSERT project
    and materials
        loop each material row
            FE->>BE: POST /add/material/{projectId}
            BE->>DB: INSERT material
        end
    and labour
        loop each labour row
            FE->>BE: POST /add/labour/{projectId}
            BE->>DB: INSERT labour
        end
    end
```

---

## 🗺️ Roadmap

* **Variation tab** — add editing and 10-per-page paging to the variation tables, and decide whether variation items should also stay in the main Materials and Labour tabs.

---

## 🛠️ Tech Stack

* **Frontend:** React, Vite, TypeScript, Tailwind CSS, react-router-dom
* **Backend:** Go (goroutines + `sync.WaitGroup` + `sync.Mutex` for concurrent AI requests), PostgreSQL (pgx)
* **File storage:** Supabase Storage
* **AI:** Google Gemini (`gemini-3.5-flash-lite`), with `openai/gpt-oss-20b` on Groq as the fallback for materials and labour
* **Excel parsing:** tealeg/xlsx
* **Infra:** Docker, Docker Compose

---

## 🧭 Not built yet

* Completed Jobs, Customer Invoices, and Xero: no backend routes, dead sidebar links.
* ServiceM8: page exists, no integration logic.
* RFQ email parsing and a variation-document parsing engine.
* Login and user accounts. The app currently runs against a single fixed user.
* Editing saved records. Only employees can be edited after creation; everything else can be added or deleted but not edited. (Imported project, materials, and labour data can be edited on the Import from Excel page before it's saved.)
