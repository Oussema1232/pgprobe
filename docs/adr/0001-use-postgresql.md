# ADR-0001: Use PostgreSQL as the project database

 **Date: 15-12-2026**
 

## Status: accepted 

## Context:
ClickHouse was the original chosen technology and this decision replaces it with postgresql

### Project: 
Build a production-grade platform to run postgresql clusters on GKE, fully automated

### Constraints: 

- Time since this is a side project on top of my daily work
- preference for a technology I already know

## Decision: 
use postgresql as a database for my project 

## Alternatives considered:
I decided not to work with ClickHouse because:
- I want to focus on the infra socle of the solution and devops best practices and since my time is limited (side project on top of my job) learning a new database would take time away from the infra work I want to practice.

## Consequences:

- more familiar technical environment since I already know postgresql 
- a challenging step to create a kubernetes operator for postgresql as solid as the already present ones
- missing the opportunity to learn a new strong technology

## Revisit if:
I start targeting jobs at ClickHouse specifically
