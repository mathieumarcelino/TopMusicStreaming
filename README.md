# Top Music Streaming

![Langage](https://img.shields.io/badge/Langage-Go-1d50de)
![Langage](https://img.shields.io/badge/Langage-JavaScript-1d50de)
![Framework](https://img.shields.io/badge/Framework-React-fa8925)
![Taille](https://img.shields.io/badge/Taille-1,9Mo-f12222)
![Open Source](https://badges.frapsoft.com/os/v2/open-source.svg?v=103)

Classement quotidien des 100 titres les plus écoutés, calculé à partir de leur position moyenne sur
Spotify, Apple Music et Deezer, pour 11 pays. Une API en Go collecte et trie les classements, un
site React les affiche.

Le projet est accessible en ligne sur **[music.mathi3u.com](https://music.mathi3u.com/)**.

<p align="center">
	<img src="resources/misc/thumbnail.png" width="750">
</p>

## 📋 Sommaire

* **[📋 Sommaire](#-sommaire)**
* **[🛠️ Installation](#%EF%B8%8F-installation)**
	* [📦 Dépendances](#-dépendances)
	* [🚀 Lancement](#-lancement)
* **[🙏 Crédits](#-crédits)**

## 🛠️ Installation

### 📦 Dépendances

Go ≥ 1.19 pour l'API (à la racine) et Node ≥ 18 pour le site (dossier `front/`)

```console
$ go mod download
$ cd front && npm ci
```

### 🚀 Lancement

Lancer l'API : en mode `local`, elle collecte tous les classements au démarrage
(pochettes récupérées via l'API publique de Deezer)

```console
$ cp .env.example .env
$ make run
```

Lancer le site, qui relaie les appels `/api` vers l'API locale

```console
$ cd front && npm start
```

Le site est alors accessible sur **[http://localhost:3000](http://localhost:3000)**.

L'API seule répond sur **[http://localhost:9990/?country=fr](http://localhost:9990/?country=fr)**
(pays : `ww`, `us`, `fr`, `uk`, `jp`, `kr`, `tr`, `de`, `es`, `pt`, `it`).

## 🙏 Crédits

* [**Mathieu Marcelino**](https://github.com/mathieumarcelino) — créateur du projet.
* [**Lucas Neves Pereira**](https://github.com/lucasnevespereira) — contributeur de l'API.
