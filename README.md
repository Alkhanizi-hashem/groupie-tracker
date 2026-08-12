# Groupie Tracker

## Overview

Groupie Tracker is a server-rendered Go web application that presents music artist information. It loads the Groupie Trackers artists API, adds three locally defined artist records, and provides detail pages with members, formation data, first-album information, and either concert dates or local album lists.

This repository is a portfolio mirror of a collaborative Reboot01 project and preserves the original project history.

## Implemented Capabilities

- Fetches and displays artists from the Groupie Trackers artists endpoint.
- Adds local records for TOOL, Ghost, and Opeth to the home-page results.
- Shows artist images, names, creation years, members, and member counts.
- Loads an API artist's relation endpoint to display concert dates grouped by location.
- Sorts concert locations by their most recent parsed concert date.
- Displays album lists as fallback detail content for the locally defined records.
- Serves local CSS and an error page for unknown routes.

## Stack

- Go 1.22.4
- Go standard library: `net/http`, `html/template`, `encoding/json`, `sort`, and `time`
- Server-rendered HTML and CSS
- Groupie Trackers API: `https://groupietrackers.herokuapp.com/api`

The project has no third-party Go module dependencies.

## Architecture

- `main.go` registers routes, serves `styles/`, and starts the fixed `:8080` HTTP listener.
- `handlefuncs.go` implements the home, artist-detail, and error handlers.
- `structs.go` defines the API/view models and performs artists and relations API requests.
- `TextMaker.go` creates display text and sorts concert locations and dates.
- `templates/` contains the home, artist, and error views. `templates/Test.html` is a static development fixture and is not registered as a route.
- `styles/` contains page-specific CSS.

The application reads templates and styles through relative paths, so it must be started from the repository root.

## Prerequisites

- Go 1.22.4 or a compatible newer Go release
- Port `8080` available on the host
- Internet access to load Groupie Trackers API data and remote image/font assets

## Run

```sh
go run .
```

Open <http://localhost:8080>. Select an artist card to submit the detail form and open that artist's page.

## Build

```sh
go build -o groupie-tracker .
./groupie-tracker
```

Run the executable from the repository root so that `templates/` and `styles/` can be resolved.

## Inputs And Example Flow

This application has no command-line input beyond starting the server. Its primary input is the artist card selected in the browser:

1. Visit <http://localhost:8080>.
2. Wait for the artist catalog to load.
3. Select a card such as **Queen**, **TOOL**, or **Ghost**.
4. Review the artist's members and either concert or album information.

The home page submits artist fields as a `POST` form to `/artist`; `/artist` is not a `GET` page.

## Routes

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/` | Fetch and display the artist catalog |
| `POST` | `/artist` | Render details for the submitted artist |
| `GET` | `/error` | Display the error page |
| `GET` | `/styles/*` | Serve CSS files |

## Limitations

- The application depends on the availability and response format of the remote Groupie Trackers API.
- HTTP requests use the default client without explicit timeouts or response-status validation.
- Artist detail fields are accepted from the submitted browser form rather than reloaded by a server-side artist ID.
- The listen address and port are fixed at `:8080`.
- API and server-startup failures are printed or ignored rather than presented through a consistent error view.
- There is no search, filtering, persistence, authentication, or offline data cache.
- There are no automated tests in the repository.
