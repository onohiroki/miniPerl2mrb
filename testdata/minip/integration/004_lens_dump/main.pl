use strict;
use warnings;
use Data::Dumper;

{
    package LD;
    sub new { bless { name => $_[1], values => [1, 2, 3] }, $_[0] }
}

my $obj = LD->new("lens");
my $copy = Data::Dumper::Load(Dumper($obj));
print ref($copy), "|", $copy->{name}, "|", $copy->{values}[2], "\n";
