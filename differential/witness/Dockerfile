FROM debian:bookworm-slim
RUN dpkg --add-architecture i386 && apt-get update && apt-get install -y --no-install-recommends wine wine32:i386 wine64 xvfb xdotool x11-utils ffmpeg imagemagick libgl1-mesa-dri:i386 libgl1:i386 libgl1-mesa-dri mesa-utils procps winbind && rm -rf /var/lib/apt/lists/*
