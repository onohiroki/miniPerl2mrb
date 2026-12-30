# miniPerl runtime. Compiled to perllib.mrb and embedded into every program.
module P
  class Cell
    attr_accessor :value, :pos

    def initialize(value = nil)
      @value = value
      @pos = 0
    end

    def get
      @value
    end

    def set(value)
      @value = value
      @pos = 0
    end

    def post_inc
      old = @value
      @value = (old.is_a?(Integer) || old.is_a?(Float)) ? old + 1 : P.add(old, 1)
      @pos = 0
      old
    end

    def pre_inc
      old = @value
      @value = (old.is_a?(Integer) || old.is_a?(Float)) ? old + 1 : P.add(old, 1)
      @pos = 0
      @value
    end

    def post_dec
      old = @value
      @value = (old.is_a?(Integer) || old.is_a?(Float)) ? old - 1 : P.sub(old, 1)
      @pos = 0
      old
    end

    def pre_dec
      old = @value
      @value = (old.is_a?(Integer) || old.is_a?(Float)) ? old - 1 : P.sub(old, 1)
      @pos = 0
      @value
    end

    def add_assign(v)
      cur = @value
      if (cur.is_a?(Integer) || cur.is_a?(Float)) && (v.is_a?(Integer) || v.is_a?(Float))
        cur = cur + v
      else
        cur = P.add(cur, v)
      end
      @value = cur
      @pos = 0
      cur
    end

    def sub_assign(v)
      cur = @value
      if (cur.is_a?(Integer) || cur.is_a?(Float)) && (v.is_a?(Integer) || v.is_a?(Float))
        cur = cur - v
      else
        cur = P.sub(cur, v)
      end
      @value = cur
      @pos = 0
      cur
    end

    def mul_assign(v)
      cur = @value
      if (cur.is_a?(Integer) || cur.is_a?(Float)) && (v.is_a?(Integer) || v.is_a?(Float))
        cur = cur * v
      else
        cur = P.mul(cur, v)
      end
      @value = cur
      @pos = 0
      cur
    end

    def div_assign(v)
      cur = P.div(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def mod_assign(v)
      cur = P.mod(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def pow_assign(v)
      cur = P.pow(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def concat_assign(v)
      cur = @value
      v = v.get if v.is_a?(Cell)
      if cur.is_a?(String) && v.is_a?(String)
        cur = cur + v
      else
        cur = P.concat(cur, v)
      end
      @value = cur
      @pos = 0
      cur
    end

    def lshift_assign(v)
      cur = P.lshift(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def rshift_assign(v)
      cur = P.rshift(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def band_assign(v)
      cur = P.band(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def bor_assign(v)
      cur = P.bor(@value, v)
      @value = cur
      @pos = 0
      cur
    end

    def bxor_assign(v)
      cur = P.bxor(@value, v)
      @value = cur
      @pos = 0
      cur
    end
  end

  class ErrCell
    attr_accessor :pos

    def initialize
      @pos = 0
    end

    def get
      P.get_err
    end

    def set(value)
      P.set_err(value)
      @pos = 0
      value
    end

    def value
      P.get_err
    end

    def value=(v)
      P.set_err(v)
    end
  end

  class AV
    attr_accessor :class_name

    def initialize(values = nil)
      @cells = []
      @class_name = nil
      if values
        i = 0
        n = values.length
        while i < n
          v = values[i]
          @cells << (v.is_a?(Cell) ? v : Cell.new(v))
          i += 1
        end
      end
      @iter_keys = nil
      @iter_index = 0
    end

    def cells
      @cells
    end

    def size
      @cells.length
    end

    def empty?
      @cells.empty?
    end

    def clear
      @cells.clear
      @iter_keys = nil
      @iter_index = 0
      self
    end

    def raw(index)
      index = P.int(index) unless index.is_a?(Integer)
      len = @cells.length
      index += len if index < 0
      return nil if index < 0 || index >= len
      @cells[index]
    end

    def cell(index, create = false)
      index = P.int(index) unless index.is_a?(Integer)
      if index < 0
        index += @cells.length
        return Cell.new(nil) unless create || index >= 0
      end
      if create
        return Cell.new(nil) if index < 0
        while @cells.length <= index
          @cells << Cell.new(nil)
        end
        c = @cells[index]
        if c.nil?
          c = Cell.new(nil)
          @cells[index] = c
        end
        return c
      end
      return Cell.new(nil) if index < 0 || index >= @cells.length
      @cells[index] || Cell.new(nil)
    end

    def get(index)
      index = P.int(index) unless index.is_a?(Integer)
      len = @cells.length
      index += len if index < 0
      return nil if index < 0 || index >= len
      c = @cells[index]
      c ? c.get : nil
    end

    def set(index, value)
      index = P.int(index) unless index.is_a?(Integer)
      index += @cells.length if index < 0
      return nil if index < 0
      while @cells.length <= index
        @cells << Cell.new(nil)
      end
      c = @cells[index]
      if c.nil?
        c = Cell.new(nil)
        @cells[index] = c
      end
      c.set(value)
      value
    end

    def exists(index)
      index = P.int(index) unless index.is_a?(Integer)
      index += @cells.length if index < 0
      return false if index < 0 || index >= @cells.length
      !@cells[index].nil?
    end

    def delete(index)
      index = P.int(index) unless index.is_a?(Integer)
      index += @cells.length if index < 0
      return nil if index < 0 || index >= @cells.length
      c = @cells[index]
      @cells[index] = nil
      reset_iter
      c ? c.get : nil
    end

    def push_cell(cell)
      @cells << (cell || Cell.new(nil))
      @iter_keys = nil
      @iter_index = 0
      self
    end

    def push(value)
      @cells << Cell.new(value)
      @iter_keys = nil
      @iter_index = 0
      self
    end

    def push_values(values)
      values.each { |v| push(v) }
      self
    end

    def pop_cell
      @iter_keys = nil
      @iter_index = 0
      c = @cells.pop
      c || Cell.new(nil)
    end

    def shift_cell
      @iter_keys = nil
      @iter_index = 0
      c = @cells.shift
      c || Cell.new(nil)
    end

    def unshift_cells(cells)
      @cells = cells + @cells
      reset_iter
      self
    end

    def slice(indices)
      AV.new(indices.map { |i| cell(i) })
    end

    def slice_values(first, last)
      out = AV.new
      return out if first > last
      (first..last).each { |i| out.push_cell(cell(i)) }
      out
    end

    def last
      size - 1
    end

    def set_last(index)
      n = P.int(index)
      n = -1 if n < -1
      target = n + 1
      if target <= 0
        @cells.clear
      elsif target < @cells.length
        @cells = @cells[0, target]
      else
        while @cells.length < target
          @cells << Cell.new(nil)
        end
      end
      reset_iter
      n
    end

    def replace_cells(cells)
      @cells = cells.map { |c| c || Cell.new(nil) }
      reset_iter
      self
    end

    def values
      @cells.map { |c| c ? c.get : nil }
    end

    def each_cell
      @cells.each { |c| yield(c || Cell.new(nil)) }
    end

    def reset_iter
      @iter_keys = nil
      @iter_index = 0
    end

    def each
      if @iter_keys.nil?
        @iter_keys = @cells.map { |c| c }
        @iter_index = 0
      end
      if @iter_index >= @iter_keys.length
        reset_iter
        return []
      end
      c = @iter_keys[@iter_index]
      @iter_index += 1
      [@iter_index - 1, c ? c.get : nil]
    end
  end

  class HV
    attr_accessor :class_name

    def initialize(pairs = nil)
      @map = {}
      @class_name = nil
      if pairs
        i = 0
        n = pairs.length
        while i < n
          pair = pairs[i]
          set(pair[0], pair[1])
          i += 1
        end
      end
      @iter_keys = nil
      @iter_index = 0
    end

    def key(value)
      value.is_a?(String) ? value : P.str(value)
    end

    def cell(name, create = false)
      k = key(name)
      if create
        unless @map.key?(k)
          @map[k] = Cell.new(nil)
        end
        @iter_keys = nil
        @iter_index = 0
      end
      @map[k] || Cell.new(nil)
    end

    def get(name)
      c = @map[key(name)]
      c ? c.value : nil
    end

    def set(name, value)
      @map[key(name)] = Cell.new(value)
      @iter_keys = nil
      @iter_index = 0
      self
    end

    def exists(name)
      @map.key?(key(name))
    end

    def delete(name)
      @iter_keys = nil
      @iter_index = 0
      cell = @map.delete(key(name))
      cell ? cell.get : nil
    end

    def size
      @map.length
    end

    def clear
      @map.clear
      @iter_keys = nil
      @iter_index = 0
      self
    end

    def empty?
      @map.empty?
    end

    def keys
      @map.keys
    end

    def cells
      @map.values
    end

    def values
      @map.values.map { |c| c.get }
    end

    def pairs
      out = AV.new
      @map.each { |k, c| out.push(k); out.push_cell(c) }
      out
    end

    def reset_iter
      @iter_keys = nil
      @iter_index = 0
    end

    def each
      if @iter_keys.nil?
        @iter_keys = @map.keys
        @iter_index = 0
      end
      if @iter_index >= @iter_keys.length
        reset_iter
        return []
      end
      k = @iter_keys[@iter_index]
      @iter_index += 1
      [k, @map[k].get]
    end
  end

  class Die < StandardError
  end

  class Exit < Exception
    attr_reader :code

    def initialize(code = 0)
      @code = code
      super("exit #{code}")
    end
  end

  class Sub
    def initialize(callable)
      @callable = callable
    end

    def call(args, want)
      @callable.call(args, want)
    end
  end

  class Match
    attr_reader :text, :captures, :starts, :ends

    def initialize(text, data)
      @text = text
      @captures = data.to_a
      @starts = []
      @ends = []
      (0...data.size).each do |i|
        offsets = data.offset(i)
        @starts << (offsets[0] || -1)
        @ends << (offsets[1] || -1)
      end
    end

    def capture(index)
      @captures[P.int(index)]
    end

    def whole
      @captures[0]
    end

    def pre
      @text[0...@starts[0]]
    end

    def post
      @text[@ends[0]..-1]
    end

    def last
      @captures.reverse.each { |value| return value unless value.nil? }
      nil
    end
  end

  def self.new_cell(value = nil)
    Cell.new(value)
  end

  def self.new_av(values = nil)
    AV.new(values)
  end

  def self.new_hv(pairs = nil)
    HV.new(pairs)
  end

  def self.named_sub(name)
    key = str(name)
    cache = (@named_subs ||= {})
    sub = cache[key]
    return sub unless sub.nil?
    sub = Sub.new(Object.new.method(key))
    cache[key] = sub
    sub
  end

  def self.safe_name(name)
    str(name).gsub(/[^A-Za-z0-9_]/, "_")
  end

  def self.register_sub(pkg, name)
    full = str(pkg) + "::" + str(name)
    (@subs ||= {})[full] = "__perl_" + safe_name(full)
    @dispatch_cache = nil
    @method_cache = nil
    @named_subs = nil
  end

  def self.push_sub(sub)
    (@sub_stack ||= []) << sub
    sub
  end

  def self.pop_sub
    (@sub_stack ||= []).pop
    nil
  end

  def self.current_sub
    stack = (@sub_stack ||= [])
    stack.empty? ? nil : stack[-1]
  end

  def self.set_isa(klass, list)
    av = as_av(list)
    (@isa ||= {})[str(klass)] = av.values.map { |value| str(value) }
    @dispatch_cache = nil
    av
  end

  def self.find_method(klass, name)
    by_class = (@dispatch_cache ||= {})[klass]
    if by_class
      cached = by_class[name]
      return cached unless cached.nil?
    end
    classes = [klass]
    seen = {}
    index = 0
    subs = (@subs ||= {})
    isa = (@isa ||= {})
    while index < classes.length
      current = classes[index]
      index += 1
      next if seen[current]
      seen[current] = true
      method_name = subs[current + "::" + name]
      unless method_name.nil?
        (by_class ||= ((@dispatch_cache ||= {})[klass] = {}))[name] = method_name
        return method_name
      end
      parents = isa[current]
      parents.each { |parent| classes << parent } if parents
    end
    nil
  end

  def self.dispatch(recv, name, args, want)
    recv = recv.get if recv.is_a?(Cell)
    klass = if (recv.is_a?(AV) || recv.is_a?(HV)) && recv.class_name && recv.class_name != ""
              recv.class_name
            else
              str(recv)
            end
    as_av(args).cells.unshift(Cell.new(recv))
    method_name = find_method(klass, name)
    if method_name.nil?
      raise Die, "Can't locate object method \"#{name}\" via package \"#{klass}\""
    end
    method = (@method_cache ||= {})[method_name]
    if method.nil?
      method = Object.new.method(method_name)
      @method_cache[method_name] = method
    end
    as_av(method.call(args, want))
  end

  def self.call(code, args, want)
    if code.is_a?(Sub)
      return code.call(args, want)
    elsif code.is_a?(Proc)
      push_sub(code)
      begin
        return code.call(args, want)
      ensure
        pop_sub
      end
    else
      raise Die, "Not a CODE reference"
    end
  end

  def self.want(value)
    return true if int(value) == 2
    return false if int(value) == 1
    nil
  end

  def self.truthy(value)
    return value != 0 if value.is_a?(Integer)
    return value != "" && value != "0" if value.is_a?(String)
    value = value.value if value.is_a?(Cell)
    return false if value.nil? || value == false
    return true if value == true
    return value != 0 if value.is_a?(Integer) || value.is_a?(Float)
    return value != "" && value != "0" if value.is_a?(String)
    return !value.empty? if value.is_a?(AV) || value.is_a?(HV)
    true
  end

  def self.bool(value)
    truthy(value) ? 1 : ""
  end

  def self.not(value)
    truthy(value) ? "" : 1
  end

  def self.str(value)
    return value if value.is_a?(String)
    if value.is_a?(Cell)
      value = value.value
      return value if value.is_a?(String)
    end
    return "" if value.nil?
    return value.to_s if value.is_a?(Integer)
    return "%.15g" % value if value.is_a?(Float)
    return "1" if value == true
    return "" if value == false
    return "#{value.class_name}=ARRAY(0x#{value.object_id.to_s(16)})" if value.is_a?(AV) && value.class_name
    return "#{value.class_name}=HASH(0x#{value.object_id.to_s(16)})" if value.is_a?(HV) && value.class_name
    return "ARRAY(0x#{value.object_id.to_s(16)})" if value.is_a?(AV)
    return "HASH(0x#{value.object_id.to_s(16)})" if value.is_a?(HV)
    return "CODE(0x#{value.object_id.to_s(16)})" if value.is_a?(Proc) || value.is_a?(Sub)
    value.to_s
  end

  def self.num(value)
    return value if value.is_a?(Integer) || value.is_a?(Float)
    if value.is_a?(Cell)
      value = value.value
      return value if value.is_a?(Integer) || value.is_a?(Float)
    end
    return 0 if value.nil? || value == false
    return 1 if value == true
    return value.object_id if value.is_a?(AV) || value.is_a?(HV) || value.is_a?(Proc) || value.is_a?(Sub)
    text = value.is_a?(String) ? value : P.str(value)
    if text =~ /\A\s*([+-]?\d+)\z/
      return $1.to_i
    end
    if text =~ /\A\s*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)/
      return $1.to_f
    end
    0
  end

  def self.int(value)
    return value if value.is_a?(Integer)
    num(value).to_i
  end

  def self.add(a, b)
    if a.is_a?(Integer)
      return a + b if b.is_a?(Integer)
    elsif a.is_a?(Float)
      return a + b if b.is_a?(Integer) || b.is_a?(Float)
    end
    num(a) + num(b)
  end

  def self.sub(a, b)
    if a.is_a?(Integer)
      return a - b if b.is_a?(Integer)
    elsif a.is_a?(Float)
      return a - b if b.is_a?(Integer) || b.is_a?(Float)
    end
    num(a) - num(b)
  end

  def self.mul(a, b)
    if a.is_a?(Integer)
      return a * b if b.is_a?(Integer)
    elsif a.is_a?(Float)
      return a * b if b.is_a?(Integer) || b.is_a?(Float)
    end
    num(a) * num(b)
  end

  def self.div(a, b)
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a.to_f / b.to_f
    end
    num(a).to_f / num(b).to_f
  end

  def self.mod(a, b)
    return a % b if a.is_a?(Integer) && b.is_a?(Integer)
    ia = int(a)
    ib = int(b)
    q = ia / ib
    q += 1 if (ia % ib) != 0 && (ia < 0) != (ib < 0)
    ia - q * ib
  end

  def self.pow(a, b)
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a ** b
    end
    num(a) ** num(b)
  end

  def self.lshift(a, b); int(a) << int(b); end
  def self.rshift(a, b); int(a) >> int(b); end
  def self.band(a, b); int(a) & int(b); end
  def self.bor(a, b); int(a) | int(b); end
  def self.bxor(a, b); int(a) ^ int(b); end
  def self.binvert(a); ~int(a); end

  def self.concat(a, b)
    return a + b if a.is_a?(String) && b.is_a?(String)
    str(a) + str(b)
  end

  def self.repeat(a, b)
    return a * b if a.is_a?(String) && b.is_a?(Integer)
    str(a) * int(b)
  end

  def self.eq_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a == b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a == b ? 1 : ""
    end
    num(a) == num(b) ? 1 : ""
  end

  def self.ne_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a != b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a != b ? 1 : ""
    end
    num(a) != num(b) ? 1 : ""
  end

  def self.lt_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a < b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a < b ? 1 : ""
    end
    num(a) < num(b) ? 1 : ""
  end

  def self.le_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a <= b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a <= b ? 1 : ""
    end
    num(a) <= num(b) ? 1 : ""
  end

  def self.gt_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a > b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a > b ? 1 : ""
    end
    num(a) > num(b) ? 1 : ""
  end

  def self.ge_num(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a >= b ? 1 : ""
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a >= b ? 1 : ""
    end
    num(a) >= num(b) ? 1 : ""
  end

  def self.cmp_num(a, b)
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a <=> b
    end
    num(a) <=> num(b)
  end

  def self.eq_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a == b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a == b
    end
    num(a) == num(b)
  end

  def self.ne_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a != b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a != b
    end
    num(a) != num(b)
  end

  def self.lt_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a < b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a < b
    end
    num(a) < num(b)
  end

  def self.le_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a <= b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a <= b
    end
    num(a) <= num(b)
  end

  def self.gt_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a > b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a > b
    end
    num(a) > num(b)
  end

  def self.ge_num_p(a, b)
    if a.is_a?(Integer) && b.is_a?(Integer)
      return a >= b
    end
    if (a.is_a?(Integer) || a.is_a?(Float)) && (b.is_a?(Integer) || b.is_a?(Float))
      return a >= b
    end
    num(a) >= num(b)
  end

  def self.eq_str(a, b)
    return a == b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) == str(b) ? 1 : ""
  end

  def self.ne_str(a, b)
    return a != b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) != str(b) ? 1 : ""
  end

  def self.lt_str(a, b)
    return a < b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) < str(b) ? 1 : ""
  end

  def self.le_str(a, b)
    return a <= b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) <= str(b) ? 1 : ""
  end

  def self.gt_str(a, b)
    return a > b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) > str(b) ? 1 : ""
  end

  def self.ge_str(a, b)
    return a >= b ? 1 : "" if a.is_a?(String) && b.is_a?(String)
    str(a) >= str(b) ? 1 : ""
  end

  def self.cmp_str(a, b)
    return a <=> b if a.is_a?(String) && b.is_a?(String)
    str(a) <=> str(b)
  end

  def self.eq_str_p(a, b)
    return a == b if a.is_a?(String) && b.is_a?(String)
    str(a) == str(b)
  end

  def self.ne_str_p(a, b)
    return a != b if a.is_a?(String) && b.is_a?(String)
    str(a) != str(b)
  end

  def self.lt_str_p(a, b)
    return a < b if a.is_a?(String) && b.is_a?(String)
    str(a) < str(b)
  end

  def self.le_str_p(a, b)
    return a <= b if a.is_a?(String) && b.is_a?(String)
    str(a) <= str(b)
  end

  def self.gt_str_p(a, b)
    return a > b if a.is_a?(String) && b.is_a?(String)
    str(a) > str(b)
  end

  def self.ge_str_p(a, b)
    return a >= b if a.is_a?(String) && b.is_a?(String)
    str(a) >= str(b)
  end

  def self.defined(value)
    value = value.get if value.is_a?(Cell)
    value.nil? ? "" : 1
  end

  def self.scalar(value)
    value
  end

  def self.ref(value)
    return "SCALAR" if value.is_a?(Cell)
    return "" if value.nil? || value.is_a?(String) || value.is_a?(Integer) || value.is_a?(Float) || value == true || value == false
    return "ARRAY" if value.is_a?(AV) && !value.class_name
    return "HASH" if value.is_a?(HV) && !value.class_name
    return value.class_name if value.is_a?(AV) || value.is_a?(HV)
    return "CODE" if value.is_a?(Proc) || value.is_a?(Sub)
    return "Regexp" if defined?(Regexp) && value.is_a?(Regexp)
    value.class.name
  end

  def self.list_scalar(list)
    return nil unless list.is_a?(AV)
    cells = list.cells
    return nil if cells.empty?
    c = cells[-1]
    c ? c.get : nil
  end

  def self.list_from_cell(cell)
    AV.new([cell])
  end

  def self.cell_get(cell)
    cell.get
  end

  def self.cell_set(cell, value)
    cell.set(value)
  end

  def self.av_get(av, index)
    return av.get(index) if av.is_a?(AV)
    as_av(av).get(int(index))
  end

  def self.av_set(av, index, value)
    return av.set(index, value) if av.is_a?(AV)
    as_av(av).set(int(index), value)
  end

  def self.av_cell(av, index)
    return av.cell(index) if av.is_a?(AV)
    as_av(av).cell(int(index))
  end

  def self.av_lcell(av, index)
    return av.cell(index, true) if av.is_a?(AV)
    as_av(av).cell(int(index), true)
  end

  def self.av_size(av)
    return av.size if av.is_a?(AV)
    as_av(av).size
  end

  def self.av_last(av)
    return av.last if av.is_a?(AV)
    as_av(av).last
  end

  def self.av_set_last(av, value)
    return av.set_last(value) if av.is_a?(AV)
    as_av(av).set_last(value)
  end

  def self.av_slice(av, indices)
    as_av(av).slice(as_av(indices).values)
  end

  def self.hv_get(hv, key)
    return hv.get(key) if hv.is_a?(HV)
    as_hv(hv).get(key)
  end

  def self.hv_set(hv, key, value)
    return hv.set(key, value) if hv.is_a?(HV)
    as_hv(hv).set(key, value)
  end

  def self.hv_lcell(hv, key)
    return hv.cell(key, true) if hv.is_a?(HV)
    as_hv(hv).cell(key, true)
  end

  def self.hv_size(hv)
    return hv.size if hv.is_a?(HV)
    as_hv(hv).size
  end

  def self.hv_pairs(hv)
    return hv.pairs if hv.is_a?(HV)
    as_hv(hv).pairs
  end

  def self.length(value)
    value = value.get if value.is_a?(Cell)
    if value.is_a?(String)
      value.length
    elsif value.is_a?(AV) || value.is_a?(HV)
      value.size
    else
      str(value).length
    end
  end

  def self.substr(value, offset, length = nil)
    text = str(value)
    offset = int(offset)
    if offset < 0
      offset = text.length + offset
      return "" if offset < 0
    end
    if length.nil?
      text[offset..-1] || ""
    else
      len = int(length)
      return "" if len <= 0
      text[offset, len] || ""
    end
  end

  def self.index(value, needle, offset = 0)
    text = str(value)
    pos = text.index(str(needle), int(offset))
    pos.nil? ? -1 : pos
  end

  def self.rindex(value, needle, offset = nil)
    text = str(value)
    pos = offset.nil? ? text.rindex(str(needle)) : text.rindex(str(needle), int(offset))
    pos.nil? ? -1 : pos
  end

  def self.chomp(value)
    text = str(value)
    if text.end_with?("\n")
      AV.new([text[0...-1], 1])
    else
      AV.new([text, 0])
    end
  end

  def self.chop(value)
    text = str(value)
    text.empty? ? AV.new(["", ""]) : AV.new([text[0...-1], text[-1]])
  end

  def self.lc(value); str(value).downcase; end
  def self.uc(value); str(value).upcase; end
  def self.lcfirst(value)
    text = str(value)
    text.empty? ? text : text[0].downcase + text[1..-1]
  end
  def self.ucfirst(value)
    text = str(value)
    text.empty? ? text : text[0].upcase + text[1..-1]
  end
  def self.chr(value); int(value).chr; end
  def self.ord(value); str(value)[0].ord; end
  def self.hex(value)
    text = str(value)
    if text =~ /\A\s*0x([0-9a-fA-F]+)/
      $1.to_i(16)
    elsif text =~ /\A\s*([0-9a-fA-F]+)/
      $1.to_i(16)
    else
      0
    end
  end
  def self.oct(value)
    text = str(value)
    if text =~ /\A\s*0o([0-7]+)/
      $1.to_i(8)
    elsif text =~ /\A\s*0x([0-9a-fA-F]+)/
      $1.to_i(16)
    elsif text =~ /\A\s*0b([01]+)/
      $1.to_i(2)
    elsif text =~ /\A\s*([0-7]+)/
      $1.to_i(8)
    else
      0
    end
  end
  def self.abs(value); num(value).abs; end
  def self.sqrt(value); Math.sqrt(num(value)); end
  def self.sin(value); Math.sin(num(value)); end
  def self.cos(value); Math.cos(num(value)); end
  def self.atan2(a, b); Math.atan2(num(a), num(b)); end
  def self.log(value); Math.log(num(value)); end
  def self.exp(value); Math.exp(num(value)); end
  def self.rand(*args)
    if args.empty?
      Kernel.rand
    else
      n = num(args[0])
      n = 1.0 if n == 0
      Kernel.rand * n
    end
  end
  def self.srand(*args)
    if args.empty?
      Kernel.srand
    else
      Kernel.srand(int(args[0]))
    end
  end
  def self.time
    Time.now.to_i
  end

  def self._utc_parts(epoch)
    t = epoch.to_i
    days = t / 86400
    rem = t % 86400
    rem += 86400 if rem < 0
    sec = rem % 60
    rem /= 60
    min = rem % 60
    hour = rem / 60
    # civil date from days since 1970-01-01 (algorithm by Howard Hinnant)
    z = days + 719468
    era = (z >= 0 ? z : z - 146096) / 146097
    doe = z - era * 146097
    yoe = (doe - doe/1460 + doe/36524 - doe/146096) / 365
    y = yoe + era * 400
    doy = doe - (365*yoe + yoe/4 - yoe/100)
    mp = (5*doy + 2) / 153
    d = doy - (153*mp + 2)/5 + 1
    m = mp + (mp < 10 ? 3 : -9)
    y += 1 if m <= 2
    wday = (days + 4) % 7
    wday += 7 if wday < 0
    is_leap = (y % 4 == 0 && (y % 100 != 0 || y % 400 == 0))
    yday = (doy + 59 + (is_leap ? 1 : 0)) % (365 + (is_leap ? 1 : 0))
    [sec, min, hour, d, m - 1, y - 1900, wday, yday, 0]
  end

  def self._time_parts(t, utc)
    if utc
      epoch = t.nil? ? Time.now.to_i : num(t).to_i
      return _utc_parts(epoch)
    end
    tm = t.nil? ? Time.now : Time.at(num(t))
    sec = tm.respond_to?(:sec) ? tm.sec : 0
    min = tm.respond_to?(:min) ? tm.min : 0
    hour = tm.respond_to?(:hour) ? tm.hour : 0
    mday = tm.respond_to?(:mday) ? tm.mday : (tm.respond_to?(:day) ? tm.day : 1)
    mon = tm.respond_to?(:mon) ? tm.mon - 1 : (tm.respond_to?(:month) ? tm.month - 1 : 0)
    year = tm.respond_to?(:year) ? tm.year - 1900 : 70
    wday = tm.respond_to?(:wday) ? tm.wday : 0
    yday = tm.respond_to?(:yday) ? tm.yday - 1 : 0
    isdst = tm.respond_to?(:isdst) ? (tm.isdst ? 1 : 0) : 0
    [sec, min, hour, mday, mon, year, wday, yday, isdst]
  end

  def self._fmt_time(tm)
    if tm.respond_to?(:strftime)
      tm.strftime("%a %b %e %H:%M:%S %Y")
    else
      tm.to_s
    end
  end

  def self.localtime(*args)
    t = args[0]
    want = args.length > 1 ? args[1] : 1
    parts = _time_parts(t, false)
    if int(want) == 2
      AV.new(parts)
    else
      tm = t.nil? ? Time.now : Time.at(num(t))
      _fmt_time(tm)
    end
  end

  def self._fmt_parts(parts)
    wdays = %w[Sun Mon Tue Wed Thu Fri Sat]
    mons = %w[Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec]
    sec, min, hour, mday, mon, year, wday, _yday, _isdst = parts
    y = year + 1900
    sprintf("%s %s %2d %02d:%02d:%02d %d", wdays[wday % 7], mons[mon % 12], mday, hour, min, sec, y)
  end

  def self.gmtime(*args)
    t = args[0]
    want = args.length > 1 ? args[1] : 1
    parts = _time_parts(t, true)
    if int(want) == 2
      AV.new(parts)
    else
      _fmt_parts(parts)
    end
  end
  def self.quotemeta(value)
    str(value).gsub(/([.^$*+?{}[\]\\|()])/, '\\\\\1')
  end

  def self.join(separator, list)
    sep = str(separator)
    if list.is_a?(AV)
      list.values.map { |v| str(v) }.join(sep)
    else
      str(list)
    end
  end

  def self.translate_pattern(pattern, flags)
    source = str(pattern)
    chars = source.chars
    out = ""
    in_class = false
    i = 0
    while i < chars.length
      ch = chars[i]
      if ch == "\\"
        if i + 1 >= chars.length
          out << ch
          i += 1
          next
        end
        nxt = chars[i + 1]
        if nxt == "Q"
          i += 2
          literal = ""
          while i < chars.length
            if chars[i] == "\\" && i + 1 < chars.length && chars[i + 1] == "E"
              i += 2
              break
            end
            literal << chars[i]
            i += 1
          end
          out << Regexp.escape(literal)
        elsif !in_class
          case nxt
          when "d"
            out << "[0-9]"
          when "D"
            out << "[^0-9]"
          when "w"
            out << "[A-Za-z0-9_]"
          when "W"
            out << "[^A-Za-z0-9_]"
          when "s"
            out << "[ \t\r\n\f\v]"
          when "S"
            out << "[^ \t\r\n\f\v]"
          else
            out << ch << nxt
          end
          i += 2
        else
          out << ch << nxt
          i += 2
        end
      elsif ch == "[" && !in_class
        in_class = true
        out << ch
        i += 1
      elsif ch == "]" && in_class
        in_class = false
        out << ch
        i += 1
      elsif !in_class && ch == "^" && !str(flags).include?("m")
        out << "\\A"
        i += 1
      elsif !in_class && ch == "$" && !str(flags).include?("m")
        out << "\\Z"
        i += 1
      else
        out << ch
        i += 1
      end
    end
    out
  end

  def self.regexp(pattern, flags = "")
    src = str(pattern)
    fl = str(flags)
    by_flags = (@regex_cache ||= {})[fl]
    if by_flags
      cached = by_flags[src]
      return cached unless cached.nil?
    else
      by_flags = {}
      @regex_cache[fl] = by_flags
    end
    options = 0
    options |= Regexp::IGNORECASE if fl.include?("i")
    options |= Regexp::EXTENDED if fl.include?("x")
    options |= Regexp::MULTILINE if fl.include?("s")
    re = Regexp.compile(translate_pattern(src, fl), options)
    by_flags[src] = re
    re
  end

  def self.as_regex(value)
    value.is_a?(Regexp) ? value : regexp(str(value), "")
  end

  def self.remember_match(text, data)
    @last_match = Match.new(text, data)
    $~ = data
    @last_match
  end

  def self.match(cell, pattern, global, want)
    re = pattern.is_a?(Regexp) ? pattern : as_regex(pattern)
    text = str(cell.get)
    global = global.is_a?(Integer) ? global != 0 : truthy(global)
    want = want.is_a?(Integer) ? want : int(want)

    if global && want == 1
      pos = int(cell.pos)
      return "" if pos > text.length
      data = re.match(text, pos)
      if data.nil?
        cell.pos = 0
        return ""
      end
      remember_match(text, data)
      first = data.begin(0)
      last = data.end(0)
      cell.pos = first == last && last < text.length ? last + 1 : last
      return 1
    end

    if global && want == 2
      out = AV.new
      pos = 0
      while pos <= text.length
        data = re.match(text, pos)
        break if data.nil?
        remember_match(text, data)
        if data.size > 1
          (1...data.size).each { |i| out.push(data[i]) }
        else
          out.push(data[0])
        end
        first = data.begin(0)
        last = data.end(0)
        break if first == last && last >= text.length
        pos = first == last ? last + 1 : last
      end
      return out
    end

    data = re.match(text)
    if data.nil?
      return "" if want == 1
      return AV.new if want == 2
      return nil
    end
    remember_match(text, data)
    if want == 2
      out = AV.new
      if data.size > 1
        (1...data.size).each { |i| out.push(data[i]) }
      else
        out.push(1)
      end
      return out
    end
    want == 0 ? nil : 1
  end

  def self.match_capture(index)
    @last_match.nil? ? nil : @last_match.capture(index)
  end

  def self.match_whole
    @last_match.nil? ? nil : @last_match.whole
  end

  def self.match_pre
    @last_match.nil? ? nil : @last_match.pre
  end

  def self.match_post
    @last_match.nil? ? nil : @last_match.post
  end

  def self.match_last
    @last_match.nil? ? nil : @last_match.last
  end

  def self.match_offsets(kind)
    return AV.new if @last_match.nil?
    offsets = str(kind) == "-" ? @last_match.starts : @last_match.ends
    AV.new(offsets)
  end

  def self.case_value(value, mode)
    return [str(value), mode] if mode.nil?
    chars = str(value).chars
    out = ""
    chars.each do |ch|
      case mode
      when "U"
        out << ch.upcase
      when "L"
        out << ch.downcase
      when "u"
        out << ch.upcase
        mode = nil
      when "l"
        out << ch.downcase
        mode = nil
      else
        out << ch
      end
    end
    [out, mode]
  end

  def self.expand_replacement(raw, data, text)
    source = str(raw)
    if !source.include?("\\") && !source.include?("$")
      return source
    end
    out = ""
    mode = nil
    i = 0
    while i < source.length
      ch = source[i]
      if ch == "\\"
        if i + 1 >= source.length
          out, mode = case_value("\\", mode)
          i += 1
          next
        end
        nxt = source[i + 1]
        case nxt
        when "U", "L", "u", "l", "E"
          mode = nxt == "E" ? nil : nxt
        when "0", "&"
          value, mode = case_value(data[0], mode)
          out << value
        when "1", "2", "3", "4", "5", "6", "7", "8", "9"
          value, mode = case_value(data[nxt.to_i], mode)
          out << value
        when "n"
          value, mode = case_value("\n", mode)
          out << value
        when "r"
          value, mode = case_value("\r", mode)
          out << value
        when "t"
          value, mode = case_value("\t", mode)
          out << value
        else
          value, mode = case_value(nxt, mode)
          out << value
        end
        i += 2
      elsif ch == "$"
        if i + 1 >= source.length
          value, mode = case_value("$", mode)
          out << value
          i += 1
          next
        end
        nxt = source[i + 1]
        if nxt >= "0" && nxt <= "9"
          j = i + 1
          j += 1 while j < source.length && source[j] >= "0" && source[j] <= "9"
          value, mode = case_value(data[source[(i + 1)...j].to_i], mode)
          out << value
          i = j
        elsif nxt == "{"
          close = source.index("}", i + 2)
          if close.nil?
            value, mode = case_value("$", mode)
            out << value
            i += 1
          else
            name = source[(i + 2)...close]
            value, mode = case_value(data[name], mode)
            out << value
            i = close + 1
          end
        else
          value = nil
          case nxt
          when "&"
            value = data[0]
          when "+"
            value = nil
            data.to_a.reverse.each do |v|
              unless v.nil?
                value = v
                break
              end
            end
          when "`"
            value = data.pre_match
          when "'"
            value = data.post_match
          end
          if value.nil? && !["&", "+", "`", "'"].include?(nxt)
            value, mode = case_value("$", mode)
            out << value
            i += 1
          else
            value, mode = case_value(value, mode)
            out << value
            i += 2
          end
        end
      else
        value, mode = case_value(ch, mode)
        out << value
        i += 1
      end
    end
    out
  end

  def self.subst(cell, pattern, replacement, global, rmode = nil)
    re = pattern.is_a?(Regexp) ? pattern : as_regex(pattern)
    text = str(cell.get)
    r = rmode.is_a?(Integer) ? rmode != 0 : truthy(rmode)
    g = global.is_a?(Integer) ? global != 0 : truthy(global)
    out = ""
    pos = 0
    count = 0
    while pos <= text.length
      data = re.match(text, pos)
      break if data.nil?
      first = data.begin(0)
      last = data.end(0)
      out << text[pos...first]
      out << expand_replacement(replacement, data, text)
      remember_match(text, data)
      count += 1
      pos = last
      break unless g
      if first == last
        break if last >= text.length
        out << text[last]
        pos = last + 1
      else
        pos = last
      end
    end
    if count == 0
      return r ? text : 0
    end
    out << text[pos..-1]
    cell.set(out) unless r
    r ? out : count
  end

  def self.subst_eval(cell, pattern, callback, global, rmode = nil)
    re = pattern.is_a?(Regexp) ? pattern : as_regex(pattern)
    text = str(cell.get)
    r = rmode.is_a?(Integer) ? rmode != 0 : truthy(rmode)
    g = global.is_a?(Integer) ? global != 0 : truthy(global)
    out = ""
    pos = 0
    count = 0
    while pos <= text.length
      data = re.match(text, pos)
      break if data.nil?
      first = data.begin(0)
      last = data.end(0)
      out << text[pos...first]
      remember_match(text, data)
      repl = call(callback, AV.new([]), 1)
      repl = list_scalar(repl) if repl.is_a?(AV)
      out << str(repl)
      count += 1
      pos = last
      break unless g
      if first == last
        break if last >= text.length
        out << text[last]
        pos = last + 1
      else
        pos = last
      end
    end
    if count == 0
      return r ? text : 0
    end
    out << text[pos..-1]
    cell.set(out) unless r
    r ? out : count
  end

  def self.translit_chars(value)
    chars = str(value).chars
    out = []
    i = 0
    while i < chars.length
      if i + 2 < chars.length && chars[i + 1] == "-"
        first = chars[i]
        last = chars[i + 2]
        if first.length == 1 && last.length == 1 && first <= last
          (first..last).each { |ch| out << ch }
          i += 3
          next
        end
      end
      out << chars[i]
      i += 1
    end
    out
  end

  def self.translit(cell, search, replacement, flags)
    sources = translit_chars(search)
    replacements = translit_chars(replacement)
    flags = str(flags)
    delete_mode = flags.include?("d")
    squeeze = flags.include?("s")
    complement = flags.include?("c")
    rmode = flags.include?("r")
    replacements = sources if replacements.empty? && !delete_mode
    src_map = {}
    sources.each { |ch| src_map[ch] = true }
    repl_last = replacements.empty? ? nil : replacements.last
    result = ""
    previous = nil
    count = 0
    str(cell.get).chars.each do |ch|
      matched = src_map.key?(ch)
      matched = !matched if complement
      unless matched
        result << ch
        previous = ch
        next
      end
      count += 1
      if delete_mode
        next
      end
      if complement
        value = repl_last
      else
        idx = sources.index(ch) || 0
        value = replacements[idx] || repl_last
      end
      next if value.nil?
      next if squeeze && previous == value
      result << value
      previous = value
    end
    cell.set(result) unless rmode
    rmode ? result : count
  end

  def self.flipflop_active(id)
    (@flipflops ||= {})[int(id)] || false
  end

  def self.flipflop_start(id, left)
    return false unless truthy(left)
    (@flipflops ||= {})[int(id)] = true
    true
  end

  def self.flipflop_finish(id, right)
    (@flipflops ||= {})[int(id)] = false if truthy(right)
    true
  end

  def self.flipflop_dot(id, right)
    if truthy(right)
      (@flipflops ||= {})[int(id)] = false
      false
    else
      (@flipflops ||= {})[int(id)] = true
      true
    end
  end

  def self.split(pattern, value, limit = 0)
    text = str(value)
    if pattern == " "
      parts = text.strip.split(/\s+/)
    elsif pattern == ""
      parts = text.chars
    else
      re = as_regex(pattern)
      if int(limit) < 0
        parts = text.split(re, -1)
      elsif int(limit) == 0
        parts = text.split(re)
        parts.pop while !parts.empty? && parts[-1] == ""
      else
        parts = text.split(re, int(limit))
      end
    end
    AV.new(parts)
  end

  def self.reverse(value)
    if value.is_a?(AV)
      AV.new(as_av(value).cells.reverse)
    else
      str(value).reverse
    end
  end

  def self.keys(hv)
    AV.new(as_hv(hv).keys)
  end

  def self.keys_count(hv)
    as_hv(hv).size
  end

  def self.values(hv)
    AV.new(as_hv(hv).cells)
  end

  def self.values_count(hv)
    as_hv(hv).size
  end

  def self.each(hv)
    AV.new(hv.each)
  end

  def self.each_one(hv)
    pair = hv.each
    pair.empty? ? nil : pair[0]
  end

  def self.exists(container, key)
    if container.is_a?(AV)
      container.exists(int(key)) ? 1 : ""
    else
      as_hv(container).exists(key) ? 1 : ""
    end
  end

  def self.delete(container, key)
    if container.is_a?(AV)
      container.delete(int(key))
    else
      as_hv(container).delete(key)
    end
  end

  def self.push(av, *values)
    target = as_av(av)
    values.each { |v| target.push(v) }
    target
  end

  def self.pop(av)
    as_av(av).pop_cell.get
  end

  def self.shift(av)
    as_av(av).shift_cell.get
  end

  def self.unshift(av, *values)
    target = as_av(av)
    cells = values.map { |v| Cell.new(v) }
    target.unshift_cells(cells)
    target
  end

  def self.splice(av, offset, length = nil, *replacements)
    target = as_av(av)
    offset = int(offset)
    offset = target.size + offset if offset < 0
    length = target.size - offset if length.nil?
    length = int(length)
    removed = []
    while length > 0 && offset < target.size
      removed << target.cells.delete_at(offset)
      length -= 1
    end
    replacements.reverse_each { |v| target.cells.insert(offset, Cell.new(v)) }
    AV.new(removed)
  end

  def self.sort(av)
    sort_values(AV.new(as_av(av).cells))
  end

  def self.sprintf(format, *args)
    fmt = str(format)
    converted = args.map do |arg|
      if arg.is_a?(Cell)
        arg.get
      else
        arg
      end
    end
    fmt % converted
  end

  def self.print(*values)
    values.each { |v| Kernel.print(str(v)) }
    1
  end

  def self.say(*values)
    values.each { |v| Kernel.print(str(v)) }
    Kernel.print("\n")
    1
  end

  def self.print_err(*values)
    values.each { |v| STDERR.print(str(v)) }
    1
  end

  def self.printf(format, *values)
    Kernel.print(sprintf(str(format), *values))
    1
  end

  def self.warn(*values)
    message = values.map { |v| str(v) }.join
    message += "\n" unless message.end_with?("\n")
    STDERR.print(message)
    ""
  end

  def self.get_err
    @perl_err.nil? ? "" : @perl_err
  end

  def self.set_err(value)
    @perl_err = str(value)
  end

  def self.os_error
    @os_error.nil? ? "" : @os_error
  end

  def self.set_os_error(value)
    @os_error = str(value)
  end

  def self.os_name
    if Object.const_defined?(:RUBY_PLATFORM)
      RUBY_PLATFORM.to_s
    else
      "unknown"
    end
  end

  def self.pid
    v = $$
    v.nil? ? 0 : v
  rescue
    0
  end

  def self.err_cell
    @err_cell ||= ErrCell.new
  end

  def self.eval_block(block, want)
    w = int(want)
    begin
      result = block.call(P.new_av([]), w)
      @perl_err = ""
      return as_av(result)
    rescue Die => e
      @perl_err = e.message
    rescue Exit
      raise
    rescue Exception => e
      @perl_err = e.message
    end
    w == 2 ? P.new_av([]) : P.new_av([P.new_cell(nil)])
  end

  def self.die(value = nil)
    raise Die, str(value)
  end

  def self.exit(code = 0)
    raise Exit.new(int(code))
  end

  def self.string_increment(text)
    return text if text.empty?
    chars = text.chars
    i = chars.length - 1
    while i >= 0 && chars[i] !~ /[A-Za-z0-9]/
      i -= 1
    end
    return text if i < 0
    carry = true
    while i >= 0 && carry
      c = chars[i]
      if c == "z"
        chars[i] = "a"
      elsif c == "Z"
        chars[i] = "A"
      elsif c == "9"
        chars[i] = "0"
      elsif c =~ /[A-Za-z]/
        chars[i] = (c.ord + 1).chr
        carry = false
      elsif c =~ /[0-9]/
        chars[i] = (c.ord + 1).chr
        carry = false
      else
        i -= 1
        next
      end
      i -= 1
    end
    if carry
      prefix = chars.join
      prefix = "A" + prefix if prefix =~ /[A-Za-z]/
      prefix = "1" + prefix if prefix =~ /[0-9]/
      return prefix
    end
    chars.join
  end

  def self.range(start, finish)
    out = AV.new
    left = num(start)
    right = num(finish)
    if start.is_a?(String) && finish.is_a?(String) && left == 0 && right == 0
      cur = str(start)
      last = str(finish)
      count = 0
      while cur != last && count < 100_000
        out.push(cur)
        cur = string_increment(cur)
        count += 1
      end
      out.push(cur) if cur == last
      return out
    end
    step = left <= right ? 1 : -1
    cur = left
    count = 0
    while (step > 0 ? cur <= right : cur >= right) && count < 1_000_000
      out.push(cur)
      cur += step
      count += 1
    end
    out
  end

  def self.as_cell(value)
    return value if value.is_a?(Cell)
    if value.is_a?(String) || value.is_a?(Integer) || value.is_a?(Float)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not a SCALAR reference"
  end

  def self.as_av(value)
    return value if value.is_a?(AV)
    return AV.new(value.map { |v| Cell.new(v) }) if value.is_a?(Array)
    if value.is_a?(String)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not an ARRAY reference (#{value.class}: #{value.inspect})"
  end

  def self.as_hv(value)
    return value if value.is_a?(HV)
    if value.is_a?(String)
      raise Die, "symbolic reference is not supported"
    end
    raise Die, "Not a HASH reference (#{value.class})"
  end

  def self.av_clear(value)
    as_av(value).clear
  end

  def self.hv_clear(value)
    as_hv(value).clear
  end

  def self.list_from_value(value)
    AV.new([Cell.new(value)])
  end

  def self.av_push_value(av, value)
    return av.push(value) if av.is_a?(AV)
    target = as_av(av)
    target.push(value)
    target
  end

  def self.av_push_cell(av, cell)
    return av.push_cell(cell) if av.is_a?(AV)
    target = as_av(av)
    target.push_cell(cell)
    target
  end

  def self.av_concat(dst, src)
    target = as_av(dst)
    as_av(src).cells.each { |cell| target.push_cell(cell) }
    target
  end

  def self.av_replace_values(av, list)
    cells = as_av(list).cells.map { |cell| Cell.new(cell.get) }
    as_av(av).replace_cells(cells)
  end

  def self.av_copy_values(list)
    AV.new(as_av(list).cells.map { |cell| Cell.new(cell.get) })
  end

  def self.av_tail(list, index)
    out = AV.new
    cells = as_av(list).cells
    i = int(index)
    while i < cells.length
      out.push_cell(Cell.new(cells[i].get))
      i += 1
    end
    out
  end

  def self.av_slice_set(av, indices, values)
    target = as_av(av)
    idx = as_av(indices).values
    vals = as_av(values).values
    idx.each_with_index do |value, i|
      target.set(int(value), vals[i])
    end
    target
  end

  def self.hv_replace_pairs(hv, list)
    target = as_hv(hv)
    values = as_av(list).values
    target.clear
    i = 0
    while i + 1 < values.length
      target.set(values[i], values[i + 1])
      i += 2
    end
    target
  end

  def self.interp_container(value)
    if value.is_a?(AV)
      value.values.map { |v| str(v) }.join(" ")
    else
      str(value)
    end
  end

  def self.xor(a, b)
    truthy(a) != truthy(b) ? 1 : ""
  end

  def self.print_list(list)
    as_av(list).values.each { |v| Kernel.print(str(v)) }
    1
  end

  def self.readline_stdin
    line = STDIN.gets
    line.nil? ? nil : line
  end

  def self.say_list(list)
    as_av(list).values.each { |v| Kernel.print(str(v)) }
    Kernel.print("\n")
    1
  end

  def self.sprintf_list(list)
    values = as_av(list).values
    return "" if values.empty?
    sprintf(values[0], *values[1..-1])
  end

  def self.printf_list(list)
    Kernel.print(sprintf_list(list))
    1
  end

  def self.print_err_list(list)
    as_av(list).values.each { |v| STDERR.print(str(v)) }
    1
  end

  def self.say_err_list(list)
    as_av(list).values.each { |v| STDERR.print(str(v)) }
    STDERR.print("\n")
    1
  end

  def self.printf_err_list(list)
    STDERR.print(sprintf_list(list))
    1
  end

  def self.join_list(list)
    values = as_av(list).values
    return "" if values.empty?
    values[1..-1].map { |v| str(v) }.join(str(values[0]))
  end

  def self.split_list(list)
    values = as_av(list).values
    return AV.new if values.length < 2
    limit = values.length >= 3 ? values[2] : 0
    split(values[0], values[1], limit)
  end

  def self.die_list(list)
    values = as_av(list).values
    raise Die, str(values.empty? ? "Died" : values[0])
  end

  def self.warn_list(list)
    values = as_av(list).values
    message = values.map { |v| str(v) }.join
    message += "\n" unless message.end_with?("\n")
    STDERR.print(message)
    ""
  end

  def self.exit_list(list)
    values = as_av(list).values
    raise Exit.new(values.empty? ? 0 : int(values[0]))
  end

  def self.sort_values(list)
    cells = as_av(list).cells
    decorated = []
    cells.each_with_index { |cell, i| decorated << [str(cell.get), i, cell] }
    decorated.sort! do |a, b|
      a[0] == b[0] ? a[1] <=> b[1] : a[0] <=> b[0]
    end
    AV.new(decorated.map { |item| item[2] })
  end

  def self.sort_with(list, comparator)
    cells = as_av(list).cells
    return AV.new(cells) if cells.length < 2
    mid = cells.length / 2
    left = sort_with(AV.new(cells[0...mid]), comparator).cells
    right = sort_with(AV.new(cells[mid..-1]), comparator).cells
    out = []
    i = 0
    j = 0
    while i < left.length && j < right.length
      if comparator.call(left[i], right[j]) <= 0
        out << left[i]
        i += 1
      else
        out << right[j]
        j += 1
      end
    end
    while i < left.length
      out << left[i]
      i += 1
    end
    while j < right.length
      out << right[j]
      j += 1
    end
    AV.new(out)
  end

  def self.reverse_values(list)
    AV.new(as_av(list).cells.reverse)
  end

  def self.push_list(av, list)
    target = as_av(av)
    as_av(list).cells.each { |cell| target.push_cell(Cell.new(cell.get)) }
    target
  end

  def self.unshift_list(av, list)
    target = as_av(av)
    target.unshift_cells(as_av(list).cells.map { |cell| Cell.new(cell.get) })
    target
  end

  def self.splice_list(av, args)
    target = as_av(av)
    values = as_av(args).values
    offset = values.empty? ? 0 : int(values[0])
    length = values.length >= 2 ? int(values[1]) : target.size - offset
    replacements = values.length >= 3 ? values[2..-1] : []
    removed = []
    while length > 0 && offset < target.size
      removed << target.cells.delete_at(offset)
      length -= 1
    end
    replacements.reverse_each { |v| target.cells.insert(offset, Cell.new(v)) }
    AV.new(removed)
  end

  def self.bless(value, klass = nil)
    target = value.is_a?(HV) ? as_hv(value) : as_av(value)
    target.class_name = str(klass)
    target
  end

  def self.wantarray
    nil
  end

  # --- Data::Dumper support ---

  def self.dumper_purity?
    gv = nil
    begin
      gv = $perl_g___Data__Dumper_Purity
    rescue Exception
      gv = nil
    end
    truthy(gv)
  end

  def self.dumper_dump(args)
    list = as_av(args)
    purity = dumper_purity?
    seen = {}
    names = {}
    fixups = []
    values = []
    list.cells.each_with_index do |cell, i|
      name = "VAR#{i + 1}"
      seen.clear
      fixups.clear
      val_str = dumper_value(cell.get, 0, seen, "$#{name}", fixups, purity)
      out_item = "$#{name} = #{val_str};\n"
      fixups.each { |f| out_item << "#{f};\n" }
      values << out_item
    end
    values.join
  end

  def self.dumper_value(v, depth, seen, path, fixups, purity)
    if v.is_a?(Cell)
      # scalar ref represented as Cell? or unwrap
      return "\\" + dumper_value(v.get, depth, seen, path, fixups, purity)
    end
    if v.nil?
      return "undef"
    end
    if v == true
      return "'1'"
    end
    if v == false
      return "''"
    end
    if v.is_a?(Integer) || v.is_a?(Float)
      return v.to_s
    end
    if v.is_a?(String)
      return dumper_quote(v)
    end
    if defined?(Regexp) && v.is_a?(Regexp)
      return "qr/" + v.source + "/"
    end
    if v.is_a?(AV) || v.is_a?(HV)
      oid = v.object_id
      if seen.key?(oid)
        if purity
          fixups << "#{path} = #{seen[oid]}"
          return "undef"
        else
          return dumper_quote("REUSED_ADDRESS")
        end
      end
      seen[oid] = path
    end
    if v.is_a?(AV)
      indent = "  " * depth
      inner = "  " * (depth + 1)
      items = []
      v.cells.each_with_index do |c, i|
        child_path = "#{path}->[#{i}]"
        items << inner + dumper_value(c.get, depth + 1, seen, child_path, fixups, purity) + ",\n"
      end
      body = "[\n" + items.join + indent + "]"
      if v.class_name && v.class_name != ""
        return "bless( #{body}, #{dumper_quote(v.class_name)} )"
      end
      return body
    end
    if v.is_a?(HV)
      indent = "  " * depth
      inner = "  " * (depth + 1)
      items = []
      v.keys.each do |k|
        child_path = "#{path}->{'#{k}'}"
        items << inner + dumper_quote(k) + " => " + dumper_value(v.get(k), depth + 1, seen, child_path, fixups, purity) + ",\n"
      end
      body = "{\n" + items.join + indent + "}"
      if v.class_name && v.class_name != ""
        return "bless( #{body}, #{dumper_quote(v.class_name)} )"
      end
      return body
    end
    dumper_quote(str(v))
  end

  def self.dumper_quote(s)
    s = s.to_s
    out = "'"
    s.each_char do |ch|
      if ch == "'" || ch == "\\"
        out << "\\" << ch
      elsif ch == "\n"
        out << "\\n"
      elsif ch == "\t"
        out << "\\t"
      elsif ch == "\r"
        out << "\\r"
      else
        out << ch
      end
    end
    out << "'"
    out
  end

  def self.dumper_load(str)
    vars = dumper_load_vars(str)
    return nil if vars.nil?
    vars.get("VAR1")
  rescue Exception => e
    raise P::Die, "Data::Dumper parse error: #{e.class}: #{e.message}"
  end

  def self.dumper_load_vars(str)
    src = str.to_s
    p = DumperParser.new(src)
    p.parse
  rescue ArgumentError => e
    raise P::Die, "Data::Dumper parse error: #{e.message}"
  end

  class DumperParser
    def initialize(src)
      @src = src
      @i = 0
      @vars = P.new_hv
      @fixups = []
    end

    def parse
      skip_ws
      while @i < @src.length
        skip_ws
        break if @i >= @src.length
        if @src[@i] == '$'
          parse_assignment
        else
          raise P::Die, "Data::Dumper parse error at #{@i}"
        end
        skip_ws
      end
      skip_ws
      if @i < @src.length
        raise P::Die, "Data::Dumper parse error at #{@i}"
      end
      apply_fixups
      @vars
    rescue ArgumentError => e
      raise P::Die, "Data::Dumper parse error at #{@i}: #{e.message}"
    rescue NoMethodError => e
      raise P::Die, "Data::Dumper parse error at #{@i}: #{e.message}"
    end

    def parse_assignment
      @i += 1 # $
      name = parse_ident
      skip_ws
      if @src[@i, 2] == "->"
        # $VAR1->{...} = ... or $VAR1->[...]=...
        @i += 2
        path = parse_path
        skip_ws
        expect('=')
        skip_ws
        val = parse_value
        skip_ws
        @i += 1 if @src[@i] == ';'
        @fixups << [name, path, val]
      else
        expect('=')
        skip_ws
        val = parse_value
        skip_ws
        @i += 1 if @src[@i] == ';'
        @vars.set(name, val)
      end
    end

    def parse_ident
      start = @i
      while @i < @src.length && @src[@i] =~ /[A-Za-z0-9_]/
        @i += 1
      end
      @src[start...@i]
    end

    def parse_path
      segs = []
      while @i < @src.length
        skip_ws
        if @src[@i] == '{'
          @i += 1
          skip_ws
          key = parse_value
          skip_ws
          expect('}')
          segs << [:hash, P.str(key)]
        elsif @src[@i] == '['
          @i += 1
          skip_ws
          idx = parse_value
          skip_ws
          expect(']')
          segs << [:array, P.int(idx)]
        else
          break
        end
      end
      segs
    end

    def resolve_path(root, path)
      target = root
      path.each do |seg|
        type, key = seg
        if type == :hash
          target = P.as_hv(target).get(key)
        else
          target = P.as_av(target).get(key)
        end
      end
      target
    end

    def apply_fixups
      @fixups.each do |name, path, val|
        root = @vars.get(name)
        next if root.nil?
        target = root
        path.each_with_index do |seg, i|
          last = (i == path.length - 1)
          type, key = seg
          if last
            if type == :hash
              P.as_hv(target).set(key, val)
            else
              P.as_av(target).set(key, val)
            end
          else
            if type == :hash
              target = P.as_hv(target).get(key)
            else
              target = P.as_av(target).get(key)
            end
          end
        end
      end
    end

    def skip_ws
      while @i < @src.length
        c = @src[@i]
        if c == ' ' || c == "\t" || c == "\n" || c == "\r"
          @i += 1
        elsif c == '#'
          while @i < @src.length && @src[@i] != "\n"
            @i += 1
          end
        else
          break
        end
      end
    end

    def expect(ch)
      if @i < @src.length && @src[@i] == ch
        @i += 1
      else
        got = @i < @src.length ? @src[@i] : "EOF"
        raise P::Die, "Data::Dumper parse error at #{@i}: expected #{ch}, got #{got}"
      end
    end

    def parse_value
      skip_ws
      return nil if @i >= @src.length
      c = @src[@i]
      if c == '{'
        return parse_hash
      elsif c == '['
        return parse_array
      elsif c == "'"
        return parse_sq_string
      elsif c == '"'
        return parse_dq_string
      elsif c == '\\'
        @i += 1
        val = parse_value
        return P.new_cell(val)
      elsif @src[@i, 5] == "undef" && !ident_char?(@src[@i + 5])
        @i += 5
        return nil
      elsif @src[@i, 5] == "bless" && !ident_char?(@src[@i + 5])
        return parse_bless
      elsif @src[@i, 2] == "qr" && (@src[@i + 2] == '/' || @src[@i + 2] == '(')
        return parse_qr
      elsif c == '-' || (c >= '0' && c <= '9')
        return parse_number
      elsif c == '$'
        # variable reference like $VAR1 or $VAR1->{...}
        @i += 1
        name = parse_ident
        val = @vars.get(name)
        skip_ws
        if @src[@i, 2] == "->"
          @i += 2
          path = parse_path
          val = resolve_path(val, path)
        end
        return val
      else
        raise P::Die, "Data::Dumper parse error at #{@i}"
      end
    end

    def ident_char?(c)
      return false if c.nil?
      c =~ /[A-Za-z0-9_]/
    end

    def parse_hash
      expect('{')
      pairs = []
      while true
        skip_ws
        if @src[@i] == '}'
          @i += 1
          break
        end
        key = parse_value
        skip_ws
        if @src[@i, 2] == "=>"
          @i += 2
        elsif @src[@i] == ','
          @i += 1
        else
          raise P::Die, "Data::Dumper parse error at #{@i}"
        end
        skip_ws
        val = parse_value
        pairs << [P.str(key), val]
        skip_ws
        @i += 1 if @src[@i] == ','
      end
      P.new_hv(pairs)
    end

    def parse_array
      expect('[')
      items = []
      while true
        skip_ws
        if @src[@i] == ']'
          @i += 1
          break
        end
        val = parse_value
        items << P.new_cell(val)
        skip_ws
        @i += 1 if @src[@i] == ','
      end
      P.new_av(items)
    end

    def parse_sq_string
      expect("'")
      out = ""
      while @i < @src.length
        c = @src[@i]
        if c == "'"
          @i += 1
          return out
        elsif c == "\\"
          @i += 1
          if @i < @src.length
            n = @src[@i]
            if n == "'" || n == "\\"
              out << n
            else
              out << "\\" << n
            end
            @i += 1
          end
        else
          out << c
          @i += 1
        end
      end
      raise P::Die, "Data::Dumper parse error at #{@i}"
    end

    def parse_dq_string
      expect('"')
      out = ""
      while @i < @src.length
        c = @src[@i]
        if c == '"'
          @i += 1
          return out
        elsif c == "\\"
          @i += 1
          if @i < @src.length
            n = @src[@i]
            case n
            when 'n' then out << "\n"
            when 't' then out << "\t"
            when 'r' then out << "\r"
            when '\\' then out << "\\"
            when '"' then out << '"'
            when '$' then out << '$'
            when '@' then out << '@'
            else out << n
            end
            @i += 1
          end
        else
          out << c
          @i += 1
        end
      end
      raise P::Die, "Data::Dumper parse error at #{@i}"
    end

    def parse_number
      start = @i
      @i += 1 if @src[@i] == '-'
      while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
        @i += 1
      end
      if @i < @src.length && @src[@i] == '.'
        @i += 1
        while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
          @i += 1
        end
        return @src[start...@i].to_f
      end
      if @i < @src.length && (@src[@i] == 'e' || @src[@i] == 'E')
        @i += 1
        @i += 1 if @i < @src.length && (@src[@i] == '+' || @src[@i] == '-')
        while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
          @i += 1
        end
        return @src[start...@i].to_f
      end
      @src[start...@i].to_i
    end

    def parse_bless
      # bless( VALUE, 'Class' )
      @i += 5 # bless
      skip_ws
      expect('(')
      skip_ws
      val = parse_value
      skip_ws
      expect(',')
      skip_ws
      klass = parse_value
      skip_ws
      expect(')')
      klass = P.str(klass)
      if val.is_a?(P::HV) || val.is_a?(P::AV)
        val.class_name = klass
      end
      val
    end

    def parse_qr
      @i += 2 # qr
      delim = @src[@i]
      @i += 1
      close = delim == '(' ? ')' : delim
      body = ""
      while @i < @src.length && @src[@i] != close
        if @src[@i] == "\\"
          body << @src[@i]
          @i += 1
          if @i < @src.length
            body << @src[@i]
            @i += 1
          end
        else
          body << @src[@i]
          @i += 1
        end
      end
      @i += 1 if @i < @src.length
      # flags
      while @i < @src.length && @src[@i] =~ /[a-z]/
        @i += 1
      end
      Regexp.new(body)
    end
  end
end


# --- JSON::PP / JSON support ---

module P
  def self.set_argv(av)
    @perl_argv = as_av(av)
    av
  end

  def self.argv
    @perl_argv ||= AV.new
  end

  def self.yaml_dump(value)
    dumper_dump(P.new_av([P.new_cell(value)]))
  end

  def self.yaml_load(text)
    dumper_load(text)
  end

  def self.basename_fn(path, *rest)
    s = str(path)
    suffix = rest.length > 0 ? str(rest[0]) : nil
    base = s.split("/").last || ""
    base = s.split("\\").last || base if !s.include?("/") && s.include?("\\")
    if suffix && suffix != "" && base.end_with?(suffix)
      base = base[0, base.length - suffix.length]
    end
    base
  end

  def self.dirname_fn(path)
    s = str(path)
    return "." if s == ""
    # remove trailing slashes
    s = s.sub(%r{/+$}, "") if s != "/"
    idx = s.rindex("/")
    return "/" if idx == 0
    return "." if idx.nil?
    s[0, idx]
  end

  def self.encode_utf8_fn(s)
    str(s)
  end

  def self.getopt_long_getoptions(args)
    av = as_av(args)
    specs = {}
    refs = {}
    i = 0
    while i < av.size
      spec = str(av.get(i))
      i += 1
      ref = av.get(i)
      i += 1
      names = spec.split(/[|=!:s+@%]/)
      # clean up spec for type
      is_bool = !spec.include?("=") && !spec.include?(":")
      names.each do |n|
        next if n.nil? || n == ""
        specs[n] = { ref: ref, bool: is_bool, spec: spec }
      end
    end
    argv = P.argv
    out = AV.new
    j = 0
    while j < argv.size
      arg = str(argv.get(j))
      if arg == "--"
        j += 1
        while j < argv.size
          out.push(argv.get(j))
          j += 1
        end
        break
      end
      if arg.start_with?("--")
        name = arg[2..-1]
        val = nil
        if name.include?("=")
          parts = name.split("=", 2)
          name = parts[0]
          val = parts[1]
        end
        sp = specs[name]
        if sp
          if sp[:bool]
            set_scalar_ref(sp[:ref], 1)
          else
            if val.nil?
              j += 1
              val = str(argv.get(j))
            end
            set_scalar_ref(sp[:ref], val)
          end
        end
      elsif arg.start_with?("-") && arg.length > 1
        name = arg[1..-1]
        sp = specs[name]
        if sp
          if sp[:bool]
            set_scalar_ref(sp[:ref], 1)
          else
            j += 1
            set_scalar_ref(sp[:ref], str(argv.get(j)))
          end
        end
      else
        out.push(arg)
      end
      j += 1
    end
    # replace @ARGV
    argv.clear
    out.cells.each { |c| argv.push_cell(Cell.new(c.get)) }
    1
  end

  def self.set_scalar_ref(ref, value)
    return if ref.nil?
    if ref.is_a?(Cell)
      ref.set(value)
    elsif ref.is_a?(HV) || ref.is_a?(AV)
      # shouldn't happen for scalar refs
    end
  end

  def self.json_true
    av = AV.new([1])
    av.class_name = "JSON::PP::Boolean"
    av
  end

  def self.json_false
    av = AV.new
    av.class_name = "JSON::PP::Boolean"
    av
  end

  def self.json_is_bool(v)
    v = v.get if v.is_a?(Cell)
    v.is_a?(AV) && v.class_name == "JSON::PP::Boolean"
  end

  def self.json_encode(data, obj)
    canonical = obj ? truthy(obj.get("_canonical")) : false
    pretty = obj ? truthy(obj.get("_pretty")) : false
    allow_blessed = obj ? truthy(obj.get("_allow_blessed")) : false
    convert_blessed = obj ? truthy(obj.get("_convert_blessed")) : false
    allow_nonref = obj ? truthy(obj.get("_allow_nonref")) : false
    ctx = { canonical: canonical, pretty: pretty, allow_blessed: allow_blessed, convert_blessed: convert_blessed, allow_nonref: allow_nonref }
    json_encode_value(data, ctx, 0)
  end

  def self.json_encode_value(v, ctx, depth)
    v = v.get if v.is_a?(Cell)
    if v.nil?
      return "null"
    end
    if json_is_bool(v)
      return v.empty? ? "false" : "true"
    end
    if v == true
      return "true"
    end
    if v == false
      return "false"
    end
    if v.is_a?(Integer)
      return v.to_s
    end
    if v.is_a?(Float)
      if v == v.to_i && v.abs < 1e15
        # keep as float-ish? Perl JSON preserves; but 1.5 should be 1.5
      end
      s = v.to_s
      return s
    end
    if v.is_a?(String)
      return json_encode_string(v)
    end
    if v.is_a?(AV)
      if v.class_name && v.class_name != "" && v.class_name != "JSON::PP::Boolean"
        if ctx[:convert_blessed]
          v = json_convert_blessed(v)
          return json_encode_value(v, ctx, depth)
        elsif !ctx[:allow_blessed]
          raise P::Die, "encountered object, but neither allow_blessed nor convert_blessed settings are enabled"
        else
          return "null"
        end
      end
      items = v.cells.map { |c| json_encode_value(c.get, ctx, depth + 1) }
      if ctx[:pretty]
        indent = "   " * depth
        inner = "   " * (depth + 1)
        return "[]" if items.empty?
        return "[\n" + items.map { |it| inner + it }.join(",\n") + "\n" + indent + "]"
      end
      return "[" + items.join(",") + "]"
    end
    if v.is_a?(HV)
      if v.class_name && v.class_name != ""
        if ctx[:convert_blessed]
          v = json_convert_blessed(v)
          return json_encode_value(v, ctx, depth)
        elsif !ctx[:allow_blessed]
          raise P::Die, "encountered object, but neither allow_blessed nor convert_blessed settings are enabled"
        else
          return "null"
        end
      end
      keys = v.keys
      keys = keys.sort if ctx[:canonical]
      if ctx[:pretty]
        indent = "   " * depth
        inner = "   " * (depth + 1)
        return "{}" if keys.empty?
        pairs = keys.map { |k| inner + json_encode_string(k) + " : " + json_encode_value(v.get(k), ctx, depth + 1) }
        return "{\n" + pairs.join(",\n") + "\n" + indent + "}"
      end
      pairs = keys.map { |k| json_encode_string(k) + ":" + json_encode_value(v.get(k), ctx, depth + 1) }
      return "{" + pairs.join(",") + "}"
    end
    if v.is_a?(Sub) || v.is_a?(Proc)
      raise P::Die, "encountered code, but JSON can only represent references to arrays or hashes"
    end
    # numbers/other scalars
    if v.is_a?(Numeric)
      return v.to_s
    end
    json_encode_string(str(v))
  end

  def self.json_convert_blessed(v)
    # try TO_JSON method
    klass = (v.is_a?(AV) || v.is_a?(HV)) ? v.class_name : nil
    if klass && klass != ""
      begin
        av = P.dispatch(v, "TO_JSON", P.new_av([]), 0)
        if av.is_a?(P::AV)
          return av.get(av.size - 1)
        end
        return av
      rescue Exception
        # fall through
      end
    end
    v
  end

  def self.json_encode_string(s)
    s = s.to_s
    out = "\""
    s.each_char do |ch|
      o = ch.ord
      if ch == "\"" || ch == "\\"
        out << "\\" << ch
      elsif ch == "\b"
        out << "\\b"
      elsif ch == "\f"
        out << "\\f"
      elsif ch == "\n"
        out << "\\n"
      elsif ch == "\r"
        out << "\\r"
      elsif ch == "\t"
        out << "\\t"
      elsif o < 0x20
        out << sprintf("\\u%04x", o)
      else
        out << ch
      end
    end
    out << "\""
    out
  end

  def self.json_decode(text)
    p = JSONPPParser.new(text.to_s)
    val = p.parse
    p.skip_ws
    if p.i < p.src.length
      raise P::Die, "JSON parse error"
    end
    val
  end

  def self.json_encode_json(data)
    json_encode(data, nil)
  end

  def self.json_decode_json(text)
    json_decode(str(text))
  end

  class JSONPPParser
    attr_reader :src, :i
    def initialize(src)
      @src = src
      @i = 0
    end

    def skip_ws
      while @i < @src.length
        c = @src[@i]
        if c == " " || c == "\t" || c == "\n" || c == "\r"
          @i += 1
        else
          break
        end
      end
    end

    def parse
      skip_ws
      raise P::Die, "JSON parse error" if @i >= @src.length
      c = @src[@i]
      if c == '{'
        return parse_object
      elsif c == '['
        return parse_array
      elsif c == '"'
        return parse_string
      elsif c == 't' && @src[@i, 4] == "true"
        @i += 4
        return P.json_true
      elsif c == 'f' && @src[@i, 5] == "false"
        @i += 5
        return P.json_false
      elsif c == 'n' && @src[@i, 4] == "null"
        @i += 4
        return nil
      elsif c == '-' || (c >= '0' && c <= '9')
        return parse_number
      else
        raise P::Die, "JSON parse error"
      end
    end

    def parse_object
      @i += 1 # {
      skip_ws
      pairs = []
      if @src[@i] == '}'
        @i += 1
        return P.new_hv(pairs)
      end
      while true
        skip_ws
        raise P::Die, "JSON parse error" unless @src[@i] == '"'
        key = parse_string
        skip_ws
        raise P::Die, "JSON parse error" unless @src[@i] == ':'
        @i += 1
        val = parse
        pairs << [key, val]
        skip_ws
        if @src[@i] == '}'
          @i += 1
          break
        elsif @src[@i] == ','
          @i += 1
        else
          raise P::Die, "JSON parse error"
        end
      end
      P.new_hv(pairs)
    end

    def parse_array
      @i += 1 # [
      skip_ws
      items = []
      if @src[@i] == ']'
        @i += 1
        return P.new_av(items)
      end
      while true
        val = parse
        items << P.new_cell(val)
        skip_ws
        if @src[@i] == ']'
          @i += 1
          break
        elsif @src[@i] == ','
          @i += 1
        else
          raise P::Die, "JSON parse error"
        end
      end
      P.new_av(items)
    end

    def parse_string
      raise P::Die, "JSON parse error" unless @src[@i] == '"'
      @i += 1
      out = ""
      while @i < @src.length
        c = @src[@i]
        if c == '"'
          @i += 1
          return out
        elsif c == '\\'
          @i += 1
          raise P::Die, "JSON parse error" if @i >= @src.length
          e = @src[@i]
          case e
          when '"', '\\', '/'
            out << e
          when 'b'
            out << "\b"
          when 'f'
            out << "\f"
          when 'n'
            out << "\n"
          when 'r'
            out << "\r"
          when 't'
            out << "\t"
          when 'u'
            hex = @src[@i+1, 4]
            raise P::Die, "JSON parse error" if hex.nil? || hex.length < 4
            code = hex.to_i(16)
            @i += 4
            out << [code].pack("U")
          else
            raise P::Die, "JSON parse error"
          end
          @i += 1
        else
          if c.ord < 0x20
            raise P::Die, "JSON parse error"
          end
          out << c
          @i += 1
        end
      end
      raise P::Die, "JSON parse error"
    end

    def parse_number
      start = @i
      @i += 1 if @src[@i] == '-'
      if @src[@i] == '0'
        @i += 1
      elsif @src[@i] >= '1' && @src[@i] <= '9'
        while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
          @i += 1
        end
      else
        raise P::Die, "JSON parse error"
      end
      is_float = false
      if @i < @src.length && @src[@i] == '.'
        is_float = true
        @i += 1
        raise P::Die, "JSON parse error" unless @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
        while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
          @i += 1
        end
      end
      if @i < @src.length && (@src[@i] == 'e' || @src[@i] == 'E')
        is_float = true
        @i += 1
        @i += 1 if @i < @src.length && (@src[@i] == '+' || @src[@i] == '-')
        raise P::Die, "JSON parse error" unless @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
        while @i < @src.length && @src[@i] >= '0' && @src[@i] <= '9'
          @i += 1
        end
      end
      num = @src[start...@i]
      is_float ? num.to_f : num.to_i
    end
  end
end

class Object
  def __perl_JSON__PP__new(args_av, want)
    obj = P.new_hv
    obj.class_name = "JSON::PP"
    obj.set("_canonical", 0)
    obj.set("_pretty", 0)
    obj.set("_utf8", 0)
    obj.set("_allow_blessed", 0)
    obj.set("_convert_blessed", 0)
    obj.set("_allow_nonref", 0)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__canonical(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_canonical", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__pretty(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_pretty", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__utf8(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_utf8", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__allow_blessed(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_allow_blessed", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__convert_blessed(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_convert_blessed", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__allow_nonref(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    obj.set("_allow_nonref", 1)
    P.new_av([P.new_cell(obj)])
  end

  def __perl_JSON__PP__encode(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    data = a.get(1)
    P.new_av([P.new_cell(P.json_encode(data, obj))])
  end

  def __perl_JSON__PP__decode(args_av, want)
    a = P.as_av(args_av)
    obj = P.as_hv(a.get(0))
    text = P.str(a.get(1))
    P.new_av([P.new_cell(P.json_decode(text))])
  end

  def __perl_JSON__PP__encode_json(args_av, want)
    a = P.as_av(args_av)
    P.new_av([P.new_cell(P.json_encode(a.get(0), nil))])
  end

  def __perl_JSON__PP__decode_json(args_av, want)
    a = P.as_av(args_av)
    P.new_av([P.new_cell(P.json_decode(P.str(a.get(0))))])
  end

  def __perl_JSON__PP__true(args_av, want)
    P.new_av([P.new_cell(P.json_true)])
  end

  def __perl_JSON__PP__false(args_av, want)
    P.new_av([P.new_cell(P.json_false)])
  end

  def __perl_JSON__PP__is_bool(args_av, want)
    a = P.as_av(args_av)
    v = a.get(0)
    P.new_av([P.new_cell(P.json_is_bool(v) ? 1 : "")])
  end

  # JSON aliases
  def __perl_JSON__new(args_av, want)
    __perl_JSON__PP__new(args_av, want)
  end
  def __perl_JSON__encode(args_av, want)
    __perl_JSON__PP__encode(args_av, want)
  end
  def __perl_JSON__decode(args_av, want)
    __perl_JSON__PP__decode(args_av, want)
  end
  def __perl_JSON__encode_json(args_av, want)
    __perl_JSON__PP__encode_json(args_av, want)
  end
  def __perl_JSON__decode_json(args_av, want)
    __perl_JSON__PP__decode_json(args_av, want)
  end
  def __perl_JSON__true(args_av, want)
    __perl_JSON__PP__true(args_av, want)
  end
  def __perl_JSON__false(args_av, want)
    __perl_JSON__PP__false(args_av, want)
  end
  def __perl_JSON__is_bool(args_av, want)
    __perl_JSON__PP__is_bool(args_av, want)
  end
  def __perl_JSON__canonical(args_av, want); __perl_JSON__PP__canonical(args_av,want); end
  def __perl_JSON__pretty(args_av, want); __perl_JSON__PP__pretty(args_av,want); end
  def __perl_JSON__utf8(args_av, want); __perl_JSON__PP__utf8(args_av,want); end
  def __perl_JSON__allow_blessed(args_av, want); __perl_JSON__PP__allow_blessed(args_av,want); end
  def __perl_JSON__convert_blessed(args_av, want); __perl_JSON__PP__convert_blessed(args_av,want); end
  def __perl_JSON__allow_nonref(args_av, want); __perl_JSON__PP__allow_nonref(args_av,want); end
end

P.register_sub("JSON::PP", "new")
P.register_sub("JSON::PP", "canonical")
P.register_sub("JSON::PP", "pretty")
P.register_sub("JSON::PP", "utf8")
P.register_sub("JSON::PP", "allow_blessed")
P.register_sub("JSON::PP", "convert_blessed")
P.register_sub("JSON::PP", "allow_nonref")
P.register_sub("JSON::PP", "encode")
P.register_sub("JSON::PP", "decode")
P.register_sub("JSON::PP", "encode_json")
P.register_sub("JSON::PP", "decode_json")
P.register_sub("JSON::PP", "true")
P.register_sub("JSON::PP", "false")
P.register_sub("JSON::PP", "is_bool")
P.register_sub("JSON", "new")
P.register_sub("JSON", "canonical")
P.register_sub("JSON", "pretty")
P.register_sub("JSON", "utf8")
P.register_sub("JSON", "allow_blessed")
P.register_sub("JSON", "convert_blessed")
P.register_sub("JSON", "allow_nonref")
P.register_sub("JSON", "encode")
P.register_sub("JSON", "decode")
P.register_sub("JSON", "encode_json")
P.register_sub("JSON", "decode_json")
P.register_sub("JSON", "true")
P.register_sub("JSON", "false")
P.register_sub("JSON", "is_bool")
