#!/bin/bash
echo "=== PROJECT CONTEXT ==="
echo "Project: $(basename "$(pwd)")"
echo "Date: $(date)"
echo ""

# 1. MODULE — only first 10 lines (direct deps only)
echo "=== MODULE ==="
head -n 20 go.mod 2>/dev/null || echo "No go.mod"

# 2. STRUCTURE — max 2 levels deep
echo -e "\n=== STRUCTURE ==="
tree -L 2 -I 'vendor|node_modules|dist|build|tmp|.git' 2>/dev/null

# 3. STRUCTS — names only, no body
echo -e "\n=== TYPES ==="
rg '^type ' --type go | grep -v '_test.go'

# 4. FUNCTIONS — names only
echo -e "\n=== FUNCTIONS ==="
rg '^func ' --type go | grep -v '_test.go' | head -n 60

# 5. SUMMARY
echo -e "\n=== SUMMARY ==="
echo "Go files: $(find . -name '*.go' | grep -v '_test.go' | wc -l)"
echo "Total LOC: $(find . -name '*.go' | xargs wc -l 2>/dev/null | tail -n 1 | awk '{print $1}')"
