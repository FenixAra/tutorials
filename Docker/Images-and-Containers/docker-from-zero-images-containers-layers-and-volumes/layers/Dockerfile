FROM debian:trixie-slim
RUN head -c 50000000 /dev/urandom > /big.bin
RUN rm /big.bin
CMD ["ls", "-l", "/"]
