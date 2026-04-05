# Cynx Agent Guide

## Purpose
Go CLI coding assistant with future multi-agent design.

## Agent Roles
- Router: classify requests
- Worker: return structured results
- Memory Manager: store session and project memory

## Memory Rules
- session_state.json updates after each prompt
- project_memory.json overwrites on exit

## Coding Rules
- keep functions small
- prefer clarity over cleverness
- avoid restructuring unless needed

## Current Goals
- add loadSession
- restructure into multiple files