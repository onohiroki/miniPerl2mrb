use strict;
use warnings;
use Getopt::Long;
my ($ray, $help) = (0, 0);
@ARGV = ("--ray", "--help");
Getopt::Long::GetOptions('ray' => \$ray, 'help|h' => \$help);
print "$ray|$help|", scalar(@ARGV), "\n";
