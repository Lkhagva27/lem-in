# 🐜 lem-in

> 🧠 Graph-based pathfinding & multi-agent simulation in Go

---

## 🌟 Goal

Move a given number of ants from **START → END** in the **minimum number of turns**.

The challenge is not only finding a path, but **optimizing the flow of multiple ants simultaneously**.

---

## ⚙️ Pipeline

Input → Parse → Graph → Pathfinding → Simulation → Output


---

## 🗺️ Graph Model
Rooms   → Nodes  
Tunnels → Edges


---

## 🚶 Movement Example
Turn 1:  L1-A
Turn 2:  L1-B L2-A
Turn 3:  L1-C L2-B L3-A
Turn 4:  L1-END L2-C L3-B


---

## 🧠 Core Algorithm

- DFS for shortest path discovery  
- Multiple path extraction for better flow  
- Turn-based simulation with collision avoidance  

---

## 🚦 Rules

- Only one ant per room (except START/END)  
- One move per ant per turn  
- No collisions allowed  

---

## ❌ Error Handling
If the input is invalid, the program must not crash and should return:
ERROR: invalid data format


## 🛠️ Tech Stack

- Language: Go (Golang)
- Standard library only
- CLI application

---

## 🧠 What I Learned

- Graph theory and DFS traversal
- Multi-agent system simulation
- Optimization under constraints
- State management in Go
- Clean CLI architecture design

---

## 🚀 Summary

This project simulates how multiple agents can efficiently navigate a constrained system using graph-based optimization and turn-based simulation.

It demonstrates how simple rules can produce complex and optimized behavior.



