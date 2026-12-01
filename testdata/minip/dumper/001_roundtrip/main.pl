use strict;
use warnings;
use Data::Dumper;
my $data = { a => 1, b => [2, 3], c => "x" };
my $dump = Dumper($data);
my $copy = Data::Dumper::Load($dump);
print $copy->{a}, "|", $copy->{b}[1], "|", $copy->{c}, "\n";
