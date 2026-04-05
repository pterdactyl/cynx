# 🚀 Cynx

> A lightweight CLI tool exploring how AI agents can assist with coding.

Cynx is a simple, experimental CLI project that simulates how a coding assistant can take a prompt, route it through an LLM, and return a structured response.

The project is focused on the **orchestration layer** around AI-assisted coding:
- prompt handling
- response structure
- memory design
- future agent separation

Cynx does **not** include a built-in model. To run it, the user connects their own LLM provider.

---

## ✨ What It Does (V1)

Cynx takes a user prompt and returns a structured response:

```
Request → Plan → Result → Warnings → Status
```

In V1, the goal is not to build a full coding platform.  
The goal is to build a clean foundation for an AI-powered coding assistant.

---

## 🧠 How It Works

Cynx follows a simple flow:

```
User Input
    ↓
Classifier
    ↓
LLM Call
    ↓
Structured Response
    ↓
Session Memory
```

This keeps the system simple while leaving room for future expansion into a more agent-based design.

---

## 🏗️ V1 Features

- ✅ CLI-based interaction
- ✅ Basic command handling (`help`, `exit`)
- ✅ Input classification (chat / plan / code)
- ✅ Structured response format
- ✅ Session-based memory
- ✅ LLM-powered responses
- ✅ Configurable provider setup

---

## 📦 Project Structure

```
cynx/
├── main.go
├── .cynx/           # local memory (ignored by git)
├── .env.example     # example model configuration
├── .gitignore
└── README.md
```

---

## 🚀 Getting Started

### 1. Clone the repo

```bash
git clone https://github.com/pterdactyl/cynx.git
cd cynx
```

### 2. Add environment variables

Create a `.env` file from the example:

```bash
cp .env.example .env
```

### 3. Choose an LLM provider

Cynx currently expects the user to connect their own model provider.

#### Option A: OpenAI-compatible API

```env
LLM_PROVIDER=openai
OPENAI_API_KEY=your_api_key_here
LLM_MODEL=gpt-4o-mini
```

#### Option B: Ollama (local model)

```env
LLM_PROVIDER=ollama
LLM_BASE_URL=http://localhost:11434
LLM_MODEL=llama3
```

### 4. Build the CLI

```bash
go build -o cynx
```

### 5. Run it

```bash
./cynx
```

---

## ⚙️ Why LLM Setup Is Required

Cynx is a coding assistant, so it depends on an LLM for reasoning and generation.

This project does **not** try to replace the model with hardcoded algorithms.  
Instead, it focuses on the engineering around the model:
- input routing
- output formatting
- memory
- future workflow expansion

That means anyone cloning the repo must connect their own model access.

---

## 🎯 Goal of This Project

This is not meant to be a production-ready coding platform.

The goal is to understand:
- how AI coding tools are structured
- how a CLI assistant can be designed
- how an agent-based system can grow from a simple foundation

---

## 🔮 Future Direction

Cynx is designed to evolve into a more complete multi-agent coding system.

### Planned Improvements

#### 🤖 Multi-Agent System
- separate planner, coder, and reviewer agents
- more specialized workflows per task

#### 🧠 Smarter Memory
- project-level memory
- session summaries
- context reuse between runs

#### 📁 File Awareness
- read project files
- analyze codebases
- suggest or apply edits

#### 🔀 Git Integration
- generate commits
- prepare pull requests
- support review-based workflows

#### 🌐 UI Layer
- optional web interface
- visualize agent decisions and memory

---

## ⚠️ Notes

- `.cynx/` stores local project/session memory and is not tracked by Git
- the compiled binary is not committed
- API keys should never be committed
- use `.env.example` as the template for setup

---

## 💡 Why This Matters

AI-assisted development is becoming a major part of software engineering.

Cynx explores:
- what sits around the model
- how coding assistants can be structured
- how a small CLI tool can grow into a larger agent system

---

## 👨‍💻 Peter Lin

Built as a learning project to explore agent-based coding systems and AI-assisted development.
