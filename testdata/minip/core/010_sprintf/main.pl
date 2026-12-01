use strict;
use warnings;

printf "%s|%d|%.2f|%e|%g|%x|%o|%b|%c|%%\n", "str", 42, 3.14159, 1234.5, 0.000123, 255, 8, 5, 65;
my $fmt = "%5s|%-5s|%05d|%+d";
print sprintf($fmt, "a", "b", 42, 7), "\n";
print sprintf("%.3g", 1 / 3), "\n";
printf "%i|%u|%E|%G\n", 42, 42, 1234.5, 0.000123;
