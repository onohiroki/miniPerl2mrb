use strict;
use warnings;

sub list { return (1, 2, 3); }
sub scalar_ret { return 42; }
sub bare { return; }
sub last_expr { 7; }

my @a = list();
print join(",", @a), "\n";
my $x = list();
print "$x\n";
print scalar_ret(), "\n";
my @b = bare();
print scalar(@b), "\n";
print last_expr(), "\n";
