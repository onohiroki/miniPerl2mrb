use strict;
use warnings;
use JSON::PP;

my $text = <<'SEQ';
SO 100 5 BK7
CIR 12
S 0 2 AIR
CIR 10
SEQ

my @lines = split /\n/, $text;
my @surfaces;
for my $line (@lines) {
    if ($line =~ /^S[O]?\s+(\S+)\s+(\S+)\s+(\S+)/) {
        push @surfaces, { radius => $1, thickness => $2, glass => $3 };
    }
}
my $json = JSON::PP->new->canonical->encode({ surfaces => \@surfaces });
my $copy = JSON::PP->new->decode($json);
print scalar(@{$copy->{surfaces}}), "|", $copy->{surfaces}[0]{radius}, "|", $copy->{surfaces}[1]{glass}, "\n";
