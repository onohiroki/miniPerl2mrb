use strict;
use warnings;
use Data::Dumper;
my $data = \7;
my $copy = Data::Dumper::Load(Dumper($data));
print ref($copy), "|", $$copy, "\n";
