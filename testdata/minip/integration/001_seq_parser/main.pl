use strict;
use warnings;

my $text = <<'SEQ';
RDM;LEN
TITLE 'test'
EPD 10
WL 587.6 486.1
REF 1
SO 100 5 1.5168:64.1
CIR 12
STO
S 0 2
CIR 10
SI
SEQ

my @lines = split /\n/, $text;
my %data = (surfaces => [], wavelengths => []);
my $cur;
for my $line (@lines) {
    if ($line =~ /^TITLE\s+'([^']+)'/) { $data{title} = $1; }
    if ($line =~ /^EPD\s+(\S+)/) { $data{epd} = $1; }
    if ($line =~ /^WL\s+(.+)/) { $data{wavelengths} = [ split /\s+/, $1 ]; }
    if ($line =~ /^\s*S[O0I]?\s+(\S+)\s+(\S+)\s*(\S*)/) {
        my $s = { radius => $1, thickness => $2 };
        if ($3 && $3 =~ /^(\d+\.\d+):(\d+\.\d+)/) {
            $s->{glass} = { index => $1, abbe => $2 };
        }
        push @{$data{surfaces}}, $s;
        $cur = $s;
    }
    if ($line =~ /^\s*CIR\s+(\S+)/) { $cur->{semidiameter} = $1 if $cur; }
    if ($line =~ /^\s*STO/) { $cur->{stop} = 1 if $cur; }
}
print $data{title}, "|", $data{epd}, "|", join(",", @{$data{wavelengths}}), "\n";
for my $s (@{$data{surfaces}}) {
    my $glass = defined $s->{glass} ? $s->{glass}{index} : "-";
    my $sd = defined $s->{semidiameter} ? $s->{semidiameter} : "-";
    my $stop = defined $s->{stop} ? "stop" : "-";
    print join("|", $s->{radius}, $s->{thickness}, $glass, $sd, $stop), "\n";
}
