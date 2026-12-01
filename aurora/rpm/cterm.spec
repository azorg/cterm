# RPM-спецификация cterm для Aurora OS 4 (armv7hl).
# Собирается целью `make aurora4-rpm-arm7` в cterm/Makefile: бинарник
# кросс-собирается на планшете (Aurora) и упаковывается здесь.
# Сборка: aurora/rpm/build-rpm.sh <arm-binary> [version]
# Установка на Aurora: rpm -U --force --nodeps \
#   --define '__transaction_validation %{nil}' cterm-<ver>-1.armv7hl.rpm
Name:           cterm
Version:        %{?ver}%{!?ver:0.0.0}
Release:        1
Summary:        cterm - terminal emulator (Aurora)
License:        Proprietary
URL:            https://example.invalid/legacyproject
BuildArch:      armv7hl
AutoReqProv:    no

%description
cterm (cterm) - эмулятор терминала с вкладками, плитками, встроенной
экранной клавиатурой и мобильным («планшетным») представлением.

%install
rm -rf %{buildroot}
mkdir -p %{buildroot}
cp -a %{_sourcedir}/root/. %{buildroot}/

%files
%{_bindir}/cterm
%{_bindir}/cterm-launcher
%{_datadir}/applications/cterm.desktop
%{_datadir}/applications/cterm-debian.desktop
%{_datadir}/icons/hicolor/scalable/apps/cterm.svg
%{_datadir}/icons/hicolor/256x256/apps/cterm.png
%{_mandir}/man1/cterm.1.gz
%{_mandir}/man5/cterm.yaml.5.gz

%changelog
* Sat Nov 21 2026 legacyproject <noreply@example.invalid> - %{version}-1
- cterm for Aurora 4 (armv7hl)
