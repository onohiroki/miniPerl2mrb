use strict;
use warnings;
use File::Basename;
print File::Basename::basename("/a/b/c.txt"), "|", File::Basename::dirname("/a/b/c.txt"), "\n";
