# foxhound

NVIDIA RTX-optimized compatibility base (`readmet3xt-lab/foxhound` lineage) extending the open-source **VIctory** Direct3D 12 translation layer with NVIDIA Streamline upscaling, memory-leak fixes, and repaired radio/cutscene audio channels.

<img width="620" height="348" alt="image" src="https://github.com/user-attachments/assets/ba32a08d-4860-4624-88e7-a2cceaa8b272" />

<img width="739" height="415" alt="image" src="https://github.com/user-attachments/assets/6b835372-e8c9-4aa5-a9d5-baa56c46c61f" />
<img width="1080" height="675" alt="image" src="https://github.com/user-attachments/assets/9bec1563-f953-4055-b8d6-8f1cdea0c8aa" />

> [!NOTE]
> Zero copyrighted game binaries, console dumps, or proprietary NVIDIA SDK DLLs are included here. Supply your own legally obtained files and signed Streamline binaries locally.

## Subsystem Improvements Over Upstream VIctory

| Subsystem | Foxhound Enhancement | Result |
| --- | --- | --- |
| **Direct3D 12 + Streamline** | Tuned DLSS Super Resolution & Frame Generation hooks | Steadier 27–30+ FPS gameplay pacing on RTX cards |
| **Audio Channels** | Fixed silent/desynced in-world radio & cutscene streams | Restored full scene audio parity |
| **Memory Allocator** | Patched long-session heap leaks | Prevents gradual slowdown across extended runs |
| **RecompLauncher** | Native GitHub API build discovery & update hook | Streamlined local testing alongside VIctory-NVIDIA |

## Launcher & Compatibility Visuals
<img width="1200" height="1200" alt="image" src="https://github.com/user-attachments/assets/ab4d0c06-1aad-435f-aa7c-88fc96400e94" />

<img width="739" height="415" alt="image" src="https://github.com/user-attachments/assets/bb3e9cbb-6523-4394-a893-eaa89cf9a5a0" />

## Environment & Launch Check

Validate your local Direct3D 12 and Streamline SDK folder before running `configs/d3d12_streamline.ini`:

```bash
go run ./cmd/foxhound-check --sdk-dir "C:\SDK\Streamline\lib\Windows_x86_64\rel"
```

See `docs/audio_and_pacing.md` for frame-pacing and audio-buffer notes.

![Uploading image.png…]()
