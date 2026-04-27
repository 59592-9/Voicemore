import struct, wave, os

# 生成 1 秒 16kHz 16bit mono 静音 WAV
sample_rate = 16000
num_samples = sample_rate  # 1 秒
pcm = b'\x00\x00' * num_samples  # 16bit 静音

with wave.open('test_audio.wav', 'wb') as wf:
    wf.setnchannels(1)
    wf.setsampwidth(2)  # 16bit
    wf.setframerate(sample_rate)
    wf.writeframes(pcm)

size = os.path.getsize('test_audio.wav')
print(f'WAV file created: test_audio.wav ({size} bytes)')
