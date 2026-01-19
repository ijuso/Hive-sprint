sum=$(find . -type f | wc -l)
totalsum=$((sum*5))
printf "\t\v Total files * 5: "$totalsum"\v\n"
