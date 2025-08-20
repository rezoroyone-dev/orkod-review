#!/bin/bash

# Script to help convert remaining model files from Gin to Fiber
# Run this script from the phealing directory

echo "Converting remaining model files from Gin to Fiber..."

# List of files that need conversion
files=(
    "models/center.go"
    "models/document.go"
    "models/healer.go"
    "models/meditation.go"
    "models/report.go"
    "models/schedule.go"
    "models/sicknessNature.go"
    "models/treatment.go"
    "sms/sms.go"
    "invoice/template.go"
)

for file in "${files[@]}"; do
    if [ -f "$file" ]; then
        echo "Processing $file..."
        
        # Backup original file
        cp "$file" "$file.backup"
        
        # Replace imports
        sed -i 's|"github.com/gin-gonic/gin"|"github.com/gofiber/fiber/v2"|g' "$file"
        
        # Replace function signatures
        sed -i 's|func \([^(]*\)(c \*gin\.Context)|func \1(c *fiber.Ctx) error|g' "$file"
        
        # Replace common Gin methods with Fiber equivalents
        sed -i 's|c\.Params\.ByName(\([^)]*\))|c.Params(\1)|g' "$file"
        sed -i 's|c\.BindJSON(\([^)]*\))|c.BodyParser(\1)|g' "$file"
        sed -i 's|c\.JSON(\([0-9]*\), \([^)]*\))|c.JSON(\2)|g' "$file"
        sed -i 's|c\.AbortWithStatusJSON(\([^,]*\), \([^)]*\))|c.Status(\1).JSON(fiber.Map{"error": \2})|g' "$file"
        sed -i 's|http\.Status|fiber.Status|g' "$file"
        
        echo "Converted $file (backup saved as $file.backup)"
    else
        echo "File $file not found, skipping..."
    fi
done

echo "Conversion complete! Please review the changes and test your application."
echo "Original files are backed up with .backup extension."
echo ""
echo "Next steps:"
echo "1. Run 'go mod tidy' to update dependencies"
echo "2. Fix any compilation errors manually"
echo "3. Test your endpoints"
echo "4. Remove .backup files when satisfied with changes"