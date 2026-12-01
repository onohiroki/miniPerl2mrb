use strict;
use warnings;
use Data::Dumper;
{
    package Foo;
    sub new { bless { v => $_[1] }, $_[0] }
}
my $data = Foo->new(42);
my $copy = Data::Dumper::Load(Dumper($data));
print ref($copy), "|", $copy->{v}, "\n";
