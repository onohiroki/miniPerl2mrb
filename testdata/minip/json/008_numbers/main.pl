use strict;
use warnings;
use JSON::PP;
my $j = JSON::PP->new;
my $copy = $j->decode('{"i":42,"f":1.5,"s":"7"}');
print $copy->{i}, "|", $copy->{f}, "|", $copy->{s}, "|", (0 + $copy->{s}), "\n";
