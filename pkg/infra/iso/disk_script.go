// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package iso

// diskToolsImage is the Docker image that makes disk images.
const diskToolsImage = "alpine:3.21"

// diskScript makes /work/disk from /work/system.tar, the files that LinuxKit
// made: a GPT disk with a boot partition (FAT32) and the root filesystem.
// SYSLINUX starts it with BIOS (amd64 only), GRUB with UEFI. Both load a small initrd: the LinuxKit
// kernel has the USB drivers as modules, so without it the kernel cannot see a
// USB drive. The initrd loads them, waits for the partition with the name of
// this disk, and starts the system on it. So the disk can be virtio, SATA, NVMe
// or USB.
const diskScript = `#!/bin/sh
set -eux

NAME=kdeps-$(cut -c1-8 /proc/sys/kernel/random/uuid)
case "$ARCH" in
    arm64) EFI_FORMAT=arm64-efi EFI_FILE=BOOTAA64.EFI BIOS_TOOLS= ;;
    *) EFI_FORMAT=x86_64-efi EFI_FILE=BOOTX64.EFI BIOS_TOOLS=syslinux ;;
esac
apk add --no-cache tar sfdisk mtools dosfstools qemu-img grub-efi \
    squashfs-tools kmod busybox-static $BIOS_TOOLS
cd /work

# The root filesystem. tar keeps the last of two files with one name, as the
# system needs it: mksquashfs would keep the first when it reads the tar file,
# and the tar of BusyBox cannot put a link in the place of a file.
OWNER=$(stat -c %u:%g system.tar)
mkdir /system
tar --warning=no-unknown-keyword -xf system.tar -C /system
rm system.tar
# LinuxKit compresses the ARM kernel, and GRUB cannot start that file
gunzip -c < /system/boot/kernel > kernel 2>/dev/null || cp /system/boot/kernel kernel
rm /system/boot/*
mksquashfs /system root.img -quiet -no-progress

# The initrd, with the USB drivers of this kernel and what they need
mkdir -p /initrd/bin /initrd/modules /initrd/dev /initrd/proc /initrd/sys /initrd/system
cp /bin/busybox.static /initrd/bin/busybox
VERSION=$(ls /system/lib/modules)
for module in xhci-pci ehci-pci ohci-pci uhci-hcd usb-storage uas; do
    modprobe -d /system -S "$VERSION" --show-depends "$module" || true
done | sed -n 's/^insmod \([^ ]*\).*/\1/p' | awk '!seen[$0]++' | while read -r file; do
    cp "$file" /initrd/modules/
    basename "$file"
done > /initrd/modules/order
cat > /initrd/init <<EOF
#!/bin/busybox sh
/bin/busybox --install -s /bin
export PATH=/bin
mount -t devtmpfs dev /dev
mount -t proc proc /proc
mount -t sysfs sys /sys
while read -r file; do insmod "/modules/\$file"; done < /modules/order
echo "kdeps: waiting for the disk $NAME"
until part=\$(grep -lx "PARTNAME=$NAME" /sys/class/block/*/uevent); do sleep 1; done
part=\${part%/uevent}
mount -t squashfs -o ro "/dev/\${part##*/}" /system
umount /proc /sys /dev
exec switch_root /system /sbin/init
EOF
chmod 755 /initrd/init
(cd /initrd && find . | cpio -o -H newc | gzip) > initrd

# Sizes in sectors of 512 bytes. Each partition starts at a whole MB.
sectors() { echo $(( ($(stat -c %s "$1") + 1048575) / 1048576 * 2048 )); }
BOOT_START=2048
BOOT_SIZE=$(( $(sectors kernel) + $(sectors initrd) + 64 * 2048 ))
ROOT_START=$(( BOOT_START + BOOT_SIZE ))
ROOT_SIZE=$(sectors root.img)

# The boot partition
truncate -s $(( BOOT_SIZE * 512 )) boot.img
mkfs.vfat -F 32 -h "$BOOT_START" boot.img
cat > grub.cfg <<EOF
search --no-floppy --file --set=root /kdeps-kernel
linux /kdeps-kernel $CMDLINE
initrd /kdeps-initrd
boot
EOF
grub-mkstandalone -O "$EFI_FORMAT" -o "$EFI_FILE" \
    --modules="part_gpt fat search search_fs_file linux normal" \
    --locales= --fonts= --themes= "boot/grub/grub.cfg=grub.cfg"
mmd -i boot.img ::/EFI ::/EFI/BOOT
mcopy -i boot.img "$EFI_FILE" "::/EFI/BOOT/$EFI_FILE"
mcopy -i boot.img kernel ::/kdeps-kernel
mcopy -i boot.img initrd ::/kdeps-initrd
if [ -n "$BIOS_TOOLS" ]; then
    cat > syslinux.cfg <<EOF
DEFAULT linux
LABEL linux
    LINUX /kdeps-kernel
    INITRD /kdeps-initrd
    APPEND $CMDLINE
EOF
    mcopy -i boot.img syslinux.cfg ::/syslinux.cfg
    syslinux --install boot.img
fi

# The disk. The last MB is for the second copy of the partition table.
truncate -s $(( (ROOT_START + ROOT_SIZE + 2048) * 512 )) disk.raw
sfdisk disk.raw <<EOF
label: gpt
start=$BOOT_START, size=$BOOT_SIZE, type=C12A7328-F81F-11D2-BA4B-00A0C93EC93B, attrs=LegacyBIOSBootable
start=$ROOT_START, size=$ROOT_SIZE, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, name=$NAME
EOF
dd if=boot.img of=disk.raw bs=1M seek=$(( BOOT_START / 2048 )) conv=notrunc
dd if=root.img of=disk.raw bs=1M seek=$(( ROOT_START / 2048 )) conv=notrunc
if [ -n "$BIOS_TOOLS" ]; then
    dd if=/usr/share/syslinux/gptmbr.bin of=disk.raw bs=440 count=1 conv=notrunc
fi

rm boot.img root.img
if [ "$FORMAT" = qcow2 ]; then
    qemu-img convert -f raw -O qcow2 disk.raw disk
else
    mv disk.raw disk
fi
chmod 644 disk
chown "$OWNER" disk
`
