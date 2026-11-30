#!/bin/bash

graphDir="graphs/"
dfm=0.5
graphStrategy="random"
min=3
max=100

for idx in $(seq 1 $1); do
    path="$graphDir/$idx"
    rm -r "$path" > /dev/null 2>&1
    mkdir -p "$path"
    
    echo "--- Graph #$idx ---"
    vert=$(($min + $RANDOM % $max))
    edges=$(($vert + ($RANDOM % $vert)))
    jsonPath="$path/graph.json"
    jsonDataPath="$path/graph_data.json"


    echo "[$vert:$edges]"
    hurl ./hurl/createGraph.hurl \
        --variable strategy=$graphStrategy \
        --variable verts=$vert \
        --variable edges=$edges \
        --variable dfm=$dfm \
        -o "$jsonPath"

    jq ".data" "$jsonPath" >> "$jsonDataPath"

    hurl ./hurl/convertToDot.hurl \
        --variable payload="$(cat $jsonDataPath)" \
        --variable graphType="$(jq ".kind" $jsonPath)" \
        -o "$path/graph.dot"

    dot -Tpng -o "$path/graph.png" "$path/graph.dot"
done
