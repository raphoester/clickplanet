# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

The mailroom: a Cloudflare Worker in Go, built to WebAssembly, that posts the players' email replies to the backend and
forwards to the operator what no note keeps. It decides nothing: all reading of a mail is in the backend. This file is
only an index (see the root [Docs rule](../../CLAUDE.md#docs-rule)).

- [The mailroom](docs/mailroom.md) — a dumb pipe; the backend's answer decides; strays forwarded, not kept; set-up steps.
