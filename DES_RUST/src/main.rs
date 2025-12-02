use std::{f32::MANTISSA_DIGITS, io};
fn main() {
    let mut My_name = String::new();
    println!("Enter name");
    io::stdin().read_line(& mut My_name).expect("Failed to read line");
   println!("{}",My_name);
   println!("{}", My_name.len());
   let b=My_name.trim();
   println!("{}",b);
   println!("{}", b.len());
}
