<div align="center">
  <img width="150" height="150" src="public/logo.svg" />
  <span>
    <h1>Anesidora</h1>
    <h3>A File hosting platform develop to try the constellation framework</h3>
  </span>
</div>

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Constellation](https://img.shields.io/badge/Constellation-v1.5.1-e8883b?style=flat-square)](https://constellation-framework.vercel.app/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4.3-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![Vercel](https://img.shields.io/badge/Deployed_on-Vercel-black?style=flat-square&logo=vercel)](https://vercel.com/)
[![License](https://img.shields.io/badge/license-MIT-green.svg?style=flat-square)](LICENSE)
[![wakatime](https://wakatime.com/badge/github/worksinshadow/anesidora.svg)](https://wakatime.com/badge/github/worksinshadow/anesidora)

Anesidora is a secure, gift-inspired file-sharing and file-hosting application built with Go and the Constellation Framework.

Inspired by Anesidora, the Greek giver of gifts, the platform reimagines file sharing as a more personal experience. Instead of simply transferring files, users can present their files as digital gifts through personalized details and shareable links.

Anesidora combines a minimal, thoughtful interface with practical file management features, including secure sharing, password protection, configurable expiration, and Telegram-powered file storage.

Its goal is simple: make sharing files feel less like transferring data and more like giving something meaningful.

---

## 👨‍💻 Developer Information

- **Lead Developer:** Ryann Kim Sesgundo

---

## 💡 Project Context & Idea

The primary mission of **Anesidora** is to transform file sharing into a premium, secure, and personalized experience.

1. **Gift-Giving Paradigm:** Every shared file is treated as a digital gift. Users can personalize each gift with a title, description, and custom access settings, making file sharing feel more intentional and meaningful.

2. **User Profiles:** Personalized dashboards allow users to manage their shared gifts, monitor activity, view file statistics, and track downloads.

3. **Robust Security:** Anesidora provides features such as password-protected downloads, configurable link expiration, public and private sharing options, and **request throttling** to help prevent automated abuse.

4. **Optimized Delivery:** Built with **Go** and the **Constellation Framework**, Anesidora aims to provide efficient server-side processing, responsive interactions, and reliable file delivery through a lightweight application architecture.

---

## Design Philosophy

### 1.1 Overview

Anesidora is designed around the idea that file sharing should feel more personal, thoughtful, and intentional. Rather than treating files as ordinary digital attachments, the platform transforms them into gifts that can be presented, personalized, and shared with others.

Inspired by Anesidora, the Greek giver of gifts, the platform takes a gift-centered approach to digital file sharing. Every shared file is given a name, accompanied by a personal note, and delivered through a dedicated link that can be protected or set to expire.

The design philosophy revolves around making digital interactions feel more human by combining simplicity, warmth, privacy, and intentional presentation.

### 1.2 Core Design Principles

#### A. Meaningful File Sharing

Anesidora treats every file as something worth presenting with care. Instead of simply uploading and distributing files, users are encouraged to give their files a title and a personal message.

This approach makes file sharing feel less transactional and more meaningful, reinforcing the idea that digital content can carry personal value.

#### B. Warm and Thoughtful Visual Identity

The visual design draws inspiration from traditional letters, archival materials, and the experience of receiving a carefully wrapped gift.

Its visual language incorporates:

- **Parchment-inspired surfaces** to create a warm, paper-like atmosphere.
- **Deep pine-colored typography** to establish contrast, readability, and visual identity.
- **Brass accents** to introduce subtle elegance and refinement.
- **Wax-seal-inspired elements** to reinforce the concept of sealed and personalized gifts.

Rather than relying on flashy gradients or overly futuristic aesthetics, Anesidora embraces a quieter, more timeless visual direction.

#### C. Simplicity and Accessibility

The interface prioritizes clarity and ease of use. Users should be able to understand the platform's purpose and share a file without navigating complicated workflows.

Features such as account-free gift creation, straightforward navigation, and a simple file-sharing process help minimize friction and make the experience accessible to different types of users.

#### D. Privacy and Trust

Privacy is an essential part of the platform's design philosophy. Anesidora gives users control over how their shared files are accessed through optional password protection and configurable expiration periods.

The interface also communicates these protections through the concept of sealed and temporary gifts, making security feel like a natural part of the sharing experience rather than a separate technical feature.

#### E. Intentional and Personal Experiences

Every design element should contribute to the overall experience of sending and receiving a digital gift.

From the naming of files to the presentation of gift details, the platform aims to create a sense of intention and anticipation. The goal is to make even a simple file transfer feel like a small, thoughtful interaction.

### 1.3 Overall Design Direction

Anesidora follows a warm, minimalist, and editorial-inspired design direction.

Its interface balances functionality with personality, using restrained visual elements to create a recognizable identity without overwhelming the user.

The overall experience should communicate three things:

1. **Care** – Every file is presented as something meaningful.
2. **Trust** – Shared content can be protected and controlled.
3. **Simplicity** – Sending and receiving gifts should remain effortless.

### 1.4 Design Goal

The ultimate goal of Anesidora's design is to redefine the ordinary experience of file sharing.

By combining a thoughtful visual identity, accessible interactions, and privacy-conscious functionality, Anesidora turns a practical digital utility into a more personal experience.

**Anesidora is not just about sending files. It is about giving them with intention.**

---

## 🎁 Gifts: Files, Notes & Seals

A gift is either a **file** (stored chunked in the Telegram vault) or a **note** (text shared directly, up to 64 KB). Both support custom links (`/gift/my-custom-gift`), expirations, and public/private visibility.

### Sealed notes

When a note is wrapped with a password, its text is encrypted with **AES-256-GCM** before it touches the database:

- The key is derived from the password with **PBKDF2-SHA256** (210,000 iterations, per-note random salt) — the same KDF used for account passwords.
- The stored form is `aesgcm1$<base64(salt || nonce || ciphertext)>`; open notes stay as raw text.
- **Everyone** — visitors *and* the owner — must enter the password to read the note. The plaintext never appears in page markup, API listings, or the database before unlocking.
- The GCM auth tag means a wrong password fails cleanly instead of returning garbage.
- Removing the password (owner must type the current password) decrypts the note back to raw, readable text; rotating the password re-seals it.

> Note: file gifts keep their original behavior — the password gates the download, and the bytes never live in the database.

---

### 🛠️ Tech Stack & Versions

- **Language:** Go 1.27.0
- **Framework:** Constellation v1.5.1
- **Styling:** Tailwind CSS 4.3 (verify installed version)
- **Database:** PostgreSQL
- **File Storage:** Telegram Bot API
- **Configuration:** Environment variables using .env

---

## 🚀 Getting Started

### Prerequisites

- Go ^1.27.0
- Constellation

### Installation

1. Clone the repository
2. Install dependencies:

```bash
  go mod download
```

3. Install Constellation CLI

```
  go install github.com/RyannKim327/constellation/cmd/constellation
```

4. Set up environment:
   ```bash
   cp .env.example .env
   ```
5. Making Migrations:
   ```bash
   constellation migrate
   ```

### Running the Application

```bash
  constellation dev
```

---

## 🎓 License

This project is open-sourced under the **MIT License**.

---

## 🤝 Credits & Acknowledgements

- Opencode Big Pickle
