; Clear 6144 bytes of screen memory.
        org 8000h
screen  equ 4000h

start:  ld hl, screen
        ld de, screen + 1
        ld bc, 6143
        ld (hl), 0
        ldir
        ret

title:  db "SOURCELOOK", 0
