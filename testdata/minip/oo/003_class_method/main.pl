use strict;
use warnings;

{
    package Maker;
    sub new { my $class = shift; return bless { v => $_[0] }, $class; }
    sub pkg { return __PACKAGE__; }
}
my $m = Maker->new(7);
print ref($m), "|", $m->{v}, "|", Maker::pkg(), "\n";
