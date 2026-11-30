# The Sleep Deprived Team
- Carter Ptak
- Samrudhi Yadgude
- Umaima Nisar
- Brian Williams

[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/YG0u44_d)

## Test Commands

### 1. Start coordinator (terminal 1)
```bash
go run . coordinator --listen 127.0.0.1:9002
```

### 2. Start seed peer (terminal 2)
```bash
go run . seed --listen 127.0.0.1:9000 --cdest 127.0.0.1:9002 --file ./tests/hello.zip --chunk-size 1024
```

### 3. Start regular peer (terminal 3)
```bash
go run . regular --listen 127.0.0.1:9001 --cdest 127.0.0.1:9002 --output-dir ./tests/output --filename hello.zip --chunk-size 1024
```

Start more seed peers for the same file on different ports to use multi-seed downloading. Add `--altruistic=true` to the regular peer command to keep it online as a seed after it finishes.

### 4. Verify downloaded file hash matches source file
```bash
bash ./tests/compare_hash.sh ./tests/hello.zip ./tests/output/hello.zip
```