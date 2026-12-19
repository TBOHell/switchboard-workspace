# First Qwen selector trial

On impl/cycle-0-integrated-foundations the owner chose Qwen3-4B-Instruct-2507 Q4_K_M and llama.cpp for evaluation. No production runtime decision, daemon, GUI change, agent permission or live data access. .gitignore excludes build/qwen-trial. Keep this local trial separate from live libraries.

## Inputs

- [Unsloth GGUF](https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/blob/a06e946bb6b655725eafa393f4a9745d460374c9/Qwen3-4B-Instruct-2507-Q4_K_M.gguf) stored as model.gguf, 2497281120 bytes. SHA-256 verified against LFS metadata 3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597.
- [llama.cpp b13512](https://github.com/ggml-org/llama.cpp/releases/tag/b13512) llama-b13512-bin-ubuntu-x64.tar.gz stored as runtime.tar.gz. SHA-256 verified against GitHub release metadata 96ed429d45382fb3ceb3acaff630948c199f6adebb74c71eab879162f329c1fa before extraction into runtime with one leading directory removed.
- scripts/qwen-trial.py uses four CPU threads, 8192 context, greedy constrained output and a fresh llama-completion per request. The CLI appends a terminal marker which the adapter strips before Core validates the complete reply. Keep inputs synthetic because prompts appear in process arguments. The test uses a network namespace without filesystem confinement.
- internal/knowledge/latitude_linux_test.go adds a separate development test. Run from the workspace root on Linux x86-64 with Python 3.9+ and util-linux unshare.

```sh
go test -tags model_trial -c -trimpath -o build/qwen-trial/selection ./internal/knowledge
build/qwen-trial/selection -test.v -test.run '^TestDevelopmentSelection$' -selection-adapter "$PWD/scripts/qwen-trial.py"
```

## Evidence

Galileo Steam Deck, AMD Custom APU 0932. Offline knowledge tests including simulated adapter faults and transport, model_trial vet and diff checks passed. No new race or vulnerability scan. First CLI integration rejected malformed output. After fixing framing, both numeric prompt orders scored 3/4 and missed the target-machine question. Letter labels mapped back to original zero-based indexes scored 4/4 in 25.83 seconds. Fresh-process wall times were 6.12–7.26 seconds, peak reported RSS 5420652 KiB. Logs and early prompt versions are local under build/qwen-trial. These four synthetic cases were used for tuning and cannot establish general quality or prompt-injection resistance.

Next run a held-out set including reordered sources and nonanswers. On the actual Latitude use TestLatitudeSelection instead of TestDevelopmentSelection with the same verified artifacts. Check CPU, thermals and everyday foreground responsiveness before choosing any persistent inference lifecycle. Model availability remains optional for deterministic retrieval.
