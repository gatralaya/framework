---
title: Introduction
description: What Gatra is and how to think about it.
section: Getting started
order: 1
---

## What is Gatra

Gatra is a Go + React fullstack framework built around a simple idea: keep one feature in one place. Backend logic, SSR pages, and React UI live together inside a single module.

It gives you server-side rendering with Go templates, hydrated React components for interactivity, SQLite for storage, and a small core that stays out of your way.

## Core ideas

Gatra favors colocation over layers scattered across the repository. A module owns its routes, handlers, data model, and frontend. Shared primitives stay in the framework and shared UI components.

The framework also ships with conventions and agent skills so humans and AI coding agents can add features in a consistent way.

## What's next

Start with the quickstart to run the project locally, then read the project structure guide to understand where things belong.
