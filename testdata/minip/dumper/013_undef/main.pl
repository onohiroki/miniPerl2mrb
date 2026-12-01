use strict;
use warnings;
use Data::Dumper;
my $data = { a => undef, b => 0, c => "" };
my $copy = Data::Dumper::Load(Dumper($data));
print((defined($copy->{a}) ? "D" : "U"), "|", $copy->{b}, "|", length($copy->{c}), "\n");
