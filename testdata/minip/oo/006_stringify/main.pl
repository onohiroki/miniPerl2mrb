use strict;
use warnings;

{
    package Thing;
    sub new { bless {}, shift }
}
my $t = Thing->new;
my $s = "$t";
$s =~ s/0x[0-9a-f]+/0xADDR/;
print $s, "\n";
print ref($t), "\n";
