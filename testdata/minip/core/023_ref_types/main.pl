use strict;
use warnings;

my $x = 1;
my @a = (1);
my %h = (a => 1);
my $code = sub { 1 };
my $re = qr/x/;
print ref(\$x), "|", ref(\@a), "|", ref(\%h), "|", ref($code), "|", ref($re), "\n";
{
    package RThing;
    sub new { bless {}, shift }
}
my $o = RThing->new;
print ref($o), "\n";
